//go:build e2e

package terminal_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"testing"
)

type result struct {
	ID     string `json:"session_id"`
	Status string
	Output string
	Code   *int  `json:"exit_code"`
	Cursor int64 `json:"next_cursor"`
}

func run(t *testing.T, h *server.Harness, a map[string]any) result {
	return server.Decode[result](t, h.Call(t, "exec_command", a))
}
func poll(t *testing.T, h *server.Harness, id string, cursor int64) result {
	return server.Decode[result](t, h.Call(t, "poll_session", map[string]any{"session_id": id, "cursor": cursor, "yield_time_ms": 1000}))
}
