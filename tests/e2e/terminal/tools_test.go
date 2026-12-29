//go:build e2e

package terminal_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"strings"
	"testing"
)

func TestTerminalTools(t *testing.T) {
	h := server.Start(t, "")
	t.Run("exec_command", func(t *testing.T) {
		r := run(t, h, map[string]any{"command": "printf hello; exit 7"})
		if r.Output != "hello" || r.Status != "exited" || r.Code == nil || *r.Code != 7 {
			t.Fatal(r)
		}
	})
	t.Run("write_stdin_poll_session", func(t *testing.T) {
		r := run(t, h, map[string]any{"command": "printf ready; read x; printf '%s' \"$x\"", "yield_time_ms": 10})
		if r.Status != "running" {
			t.Fatal(r)
		}
		first := poll(t, h, r.ID, 0)
		if first.Output != "ready" {
			t.Fatal(first)
		}
		h.Call(t, "write_stdin", map[string]any{"session_id": r.ID, "chars": "hello\n"})
		last := poll(t, h, r.ID, first.Cursor)
		if last.Output != "hello" || last.Status != "exited" {
			t.Fatal(last)
		}
	})
	t.Run("list_sessions_terminate_session", func(t *testing.T) {
		a := run(t, h, map[string]any{"command": "sleep 30", "yield_time_ms": 10})
		b := run(t, h, map[string]any{"command": "sleep 30", "yield_time_ms": 10})
		v := server.Decode[[]result](t, h.Call(t, "list_sessions", map[string]any{}))
		found := map[string]bool{}
		for _, r := range v {
			if r.Status == "running" {
				found[r.ID] = true
			}
		}
		if !found[a.ID] || !found[b.ID] {
			t.Fatal(v)
		}
		for _, id := range []string{a.ID, b.ID} {
			r := server.Decode[result](t, h.Call(t, "terminate_session", map[string]any{"session_id": id}))
			if r.Status != "terminated" {
				t.Fatal(r)
			}
		}
	})
	t.Run("pty", func(t *testing.T) {
		r := run(t, h, map[string]any{"command": "read x; printf 'got:%s' \"$x\"", "tty": true, "yield_time_ms": 10})
		h.Call(t, "write_stdin", map[string]any{"session_id": r.ID, "chars": "hello\n"})
		r = poll(t, h, r.ID, 0)
		if !strings.Contains(r.Output, "got:hello") || r.Status != "exited" {
			t.Fatal(r)
		}
	})
	t.Run("errors", func(t *testing.T) {
		h.Reject(t, "exec_command", map[string]any{"command": ""})
		for _, n := range []string{"poll_session", "terminate_session"} {
			h.Reject(t, n, map[string]any{"session_id": "missing"})
		}
		h.Reject(t, "write_stdin", map[string]any{"session_id": "missing", "chars": "x"})
	})
}
