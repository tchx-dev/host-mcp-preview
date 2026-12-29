//go:build e2e

package terminal_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"strings"
	"testing"
)

func TestOutputLimits(t *testing.T) {
	h := server.Start(t, "")
	t.Run("large_output_and_stderr", func(t *testing.T) {
		r := run(t, h, map[string]any{"command": "head -c 200000 /dev/zero | tr '\\000' x; printf stderr >&2"})
		out := r.Output
		for i := 0; i < 10 && len(out) < 200006; i++ {
			r = poll(t, h, r.ID, r.Cursor)
			out += r.Output
		}
		if out != strings.Repeat("x", 200000)+"stderr" || r.Status != "exited" {
			t.Fatal(len(out), r.Status)
		}
	})
	t.Run("buffer_overflow", func(t *testing.T) {
		r := run(t, h, map[string]any{"command": "head -c 5000000 /dev/zero | tr '\\000' x; printf END"})
		if r.Status != "exited" {
			t.Fatal(r.Status)
		}
		v := server.Decode[struct {
			Truncated bool
			Cursor    int64 `json:"next_cursor"`
		}](t, h.Call(t, "poll_session", map[string]any{"session_id": r.ID, "cursor": 0}))
		if !v.Truncated || v.Cursor <= 65536 {
			t.Fatal(v)
		}
	})
}
