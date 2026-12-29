package session

import (
	"fmt"
	"github.com/tchx-dev/host-mcp/internal/terminal/output"
	"github.com/tchx-dev/host-mcp/internal/terminal/process"
	"io"
	"sync"
	"time"
)

type Session struct {
	id       string
	process  *process.Process
	input    io.WriteCloser
	output   output.Buffer
	mu       sync.Mutex
	writeMu  sync.Mutex
	status   string
	code     *int
	done     chan struct{}
	finished time.Time
	tty      bool
}
type Result struct {
	SessionID  string `json:"session_id"`
	Status     string `json:"status"`
	ExitCode   *int   `json:"exit_code,omitempty"`
	Output     string `json:"output"`
	NextCursor int64  `json:"next_cursor"`
	Truncated  bool   `json:"truncated"`
}

func (s *Session) stop(status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != "running" {
		return
	}
	s.status = status
	_ = s.process.Kill()
}
func (s *Session) Poll(cursor int64, yield int) Result {
	if yield < 0 {
		yield = 0
	}
	if yield > 10000 {
		yield = 10000
	}
	if cursor < 0 {
		cursor = 0
	}
	if yield > 0 {
		select {
		case <-s.done:
		case <-time.After(time.Duration(yield) * time.Millisecond):
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out, next, lost := s.output.Read(cursor)
	return Result{s.id, s.status, s.code, out, next, lost}
}
func (s *Session) Write(chars string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if len(chars) > 65536 {
		return fmt.Errorf("input too large")
	}
	_, e := io.WriteString(s.input, chars)
	return e
}
func (s *Session) Stop() { s.stop("terminating") }
