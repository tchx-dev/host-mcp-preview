package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/tchx-dev/host-mcp/internal/observability/logging"
	"github.com/tchx-dev/host-mcp/internal/terminal/process"
	"log/slog"
	"sync"
	"time"
)

type Manager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	closed   bool
	logger   *slog.Logger
}

func New(logs ...*slog.Logger) *Manager {
	l := logging.Discard()
	if len(logs) > 0 {
		l = logs[0]
	}
	return &Manager{sessions: map[string]*Session{}, logger: l.With("component", "terminal")}
}
func (m *Manager) Start(command, cwd string, tty bool, timeout int) (*Session, error) {
	if command == "" {
		return nil, fmt.Errorf("empty command")
	}
	if timeout == 0 {
		timeout = 300000
	}
	if timeout < 1 || timeout > 3600000 {
		return nil, fmt.Errorf("invalid timeout")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, fmt.Errorf("manager closed")
	}
	active := 0
	for id, s := range m.sessions {
		s.mu.Lock()
		if s.status == "running" || s.status == "terminating" {
			active++
		} else if time.Since(s.finished) > 30*time.Minute {
			delete(m.sessions, id)
		}
		s.mu.Unlock()
	}
	if active >= 8 || len(m.sessions) >= 128 {
		m.logger.Warn("session limit reached", "event", "session.limit_reached", "active_sessions", active, "retained_sessions", len(m.sessions))
		return nil, fmt.Errorf("session limit reached")
	}
	var id [16]byte
	if _, e := rand.Read(id[:]); e != nil {
		return nil, e
	}
	s := &Session{id: hex.EncodeToString(id[:]), status: "running", done: make(chan struct{}), tty: tty}
	p, e := process.Start(command, cwd, tty, &s.output)
	if e != nil {
		m.logger.Error("process start failed", "event", "process.start_failed", "reason", "process_start_failed")
		return nil, e
	}
	s.process = p
	s.input = p.Input
	m.sessions[s.id] = s
	started := time.Now()
	logger := m.logger.With("session_id", s.id, "pid", p.PID())
	logger.Info("process started", "event", "process.started", "tty", tty, "timeout_ms", timeout)
	go func() {
		code, e := p.Wait(&s.output)
		s.mu.Lock()
		s.code = &code
		if s.status == "terminating" {
			s.status = "terminated"
		} else if s.status != "timed_out" {
			s.status = "exited"
			if e != nil && code < 0 {
				s.status = "failed"
			}
		}
		s.finished = time.Now()
		status := s.status
		s.mu.Unlock()
		total, lost := s.output.Stats()
		level := slog.LevelInfo
		if status == "timed_out" {
			level = slog.LevelWarn
		}
		if status == "failed" {
			level = slog.LevelError
		}
		logger.Log(nil, level, "process finished", "event", "process."+status, "status", status, "exit_code", code, "duration_ms", time.Since(started).Milliseconds(), "output_bytes", total)
		if lost > 0 {
			logger.Warn("output truncated", "event", "output.truncated", "discarded_bytes", lost)
		}
		s.input.Close()
		close(s.done)
	}()
	go func() {
		t := time.NewTimer(time.Duration(timeout) * time.Millisecond)
		defer t.Stop()
		select {
		case <-s.done:
		case <-t.C:
			s.stop("timed_out")
		}
	}()
	return s, nil
}
func (m *Manager) Get(id string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[id]
	if s == nil {
		return nil, fmt.Errorf("unknown session")
	}
	return s, nil
}
func (m *Manager) List() []Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Result{}
	for _, s := range m.sessions {
		s.mu.Lock()
		out = append(out, Result{SessionID: s.id, Status: s.status, ExitCode: s.code})
		s.mu.Unlock()
	}
	return out
}
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	all := []*Session{}
	for _, s := range m.sessions {
		all = append(all, s)
		s.Stop()
	}
	m.mu.Unlock()
	for _, s := range all {
		select {
		case <-s.done:
		case <-time.After(time.Second):
		}
	}
}
