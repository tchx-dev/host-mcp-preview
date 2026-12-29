//go:build e2e

package terminal_test

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"testing"
	"time"
)

func TestSessionLifecycle(t *testing.T) {
	h := server.Start(t, "")
	t.Run("natural_completion_and_reconnect", func(t *testing.T) {
		begin := time.Now()
		r := run(t, h, map[string]any{"command": "printf first; sleep 2; printf second; sleep 2; printf third", "yield_time_ms": 20})
		if r.Status != "running" || time.Since(begin) > time.Second {
			t.Fatal(r)
		}
		id := r.ID
		out := r.Output
		cursor := r.Cursor
		// A new protocol connection must be able to resume the same process.
		h.Client.Close()
		c := mcp.NewClient(&mcp.Implementation{Name: "reconnected", Version: "1"}, nil)
		var e error
		h.Client, e = c.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: h.Endpoint}, nil)
		if e != nil {
			t.Fatal(e)
		}
		running := 0
		for i := 0; i < 12; i++ {
			r = poll(t, h, id, cursor)
			out += r.Output
			cursor = r.Cursor
			if r.Status == "running" {
				running++
				continue
			}
			break
		}
		if running < 2 || r.Status != "exited" || r.Code == nil || *r.Code != 0 || out != "firstsecondthird" {
			t.Fatal(r, running, out)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		r := run(t, h, map[string]any{"command": "sleep 30", "timeout_ms": 100, "yield_time_ms": 10})
		deadline := time.Now().Add(3 * time.Second)
		for r.Status != "timed_out" && time.Now().Before(deadline) {
			r = poll(t, h, r.ID, 0)
		}
		if r.Status != "timed_out" {
			t.Fatal(r)
		}
	})
}
