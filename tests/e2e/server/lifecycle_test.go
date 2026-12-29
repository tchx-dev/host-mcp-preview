//go:build e2e

package server_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"testing"
)

func TestShutdown(t *testing.T) {
	h := server.Start(t, "")
	r := server.Decode[struct{ Status string }](t, h.Call(t, "exec_command", map[string]any{"command": "sleep 30", "yield_time_ms": 10}))
	if r.Status != "running" {
		t.Fatal(r)
	}
	h.Client.Close()
	h.Client = nil
	h.Stop(t)
}
