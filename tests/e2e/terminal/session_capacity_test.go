//go:build e2e

package terminal_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"testing"
)

func TestSessionCapacity(t *testing.T) {
	h := server.Start(t, "")
	t.Run("session_capacity", func(t *testing.T) {
		ids := []string{}
		for i := 0; i < 8; i++ {
			r := run(t, h, map[string]any{"command": "sleep 30", "yield_time_ms": 10})
			if r.Status != "running" {
				t.Fatal(r)
			}
			ids = append(ids, r.ID)
		}
		h.Reject(t, "exec_command", map[string]any{"command": "true"})
		for _, id := range ids {
			r := server.Decode[result](t, h.Call(t, "terminate_session", map[string]any{"session_id": id}))
			if r.Status != "terminated" {
				t.Fatal(r)
			}
		}
		r := run(t, h, map[string]any{"command": "printf recovered"})
		if r.Output != "recovered" {
			t.Fatal(r)
		}
	})
}
