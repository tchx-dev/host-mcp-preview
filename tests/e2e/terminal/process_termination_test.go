//go:build e2e

package terminal_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"strings"
	"testing"
)

func TestProcessTermination(t *testing.T) {
	h := server.Start(t, "")
	t.Run("descendant_termination", func(t *testing.T) {
		r := run(t, h, map[string]any{"command": "sleep 30 & printf '%s' $!; wait", "yield_time_ms": 20})
		if r.Output == "" {
			r = poll(t, h, r.ID, 0)
		}
		pid := strings.TrimSpace(r.Output)
		if pid == "" || strings.Trim(pid, "0123456789") != "" {
			t.Fatal(r)
		}
		v := server.Decode[result](t, h.Call(t, "terminate_session", map[string]any{"session_id": r.ID}))
		if v.Status != "terminated" {
			t.Fatal(v)
		}
		// A zombie is not a running process; container PID 1 may not reap it.
		check := run(t, h, map[string]any{"command": "if test -r /proc/" + pid + "/stat; then awk '{print $3}' /proc/" + pid + "/stat; else printf gone; fi"})
		if strings.TrimSpace(check.Output) != "Z" && check.Output != "gone" {
			t.Fatal(check)
		}
	})
}
