//go:build e2e

package observability_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"testing"
)

const secret = "PRIVATE_SENTINEL_987"

func scenario(t *testing.T) (string, string) {
	h := server.Start(t, "")

	h.Call(t, "write_file", map[string]any{"path": "private.txt", "content": secret})
	h.Call(t, "read_file", map[string]any{"path": "private.txt"})
	r := server.Decode[struct {
		ID string `json:"session_id"`
	}](t, h.Call(t, "exec_command", map[string]any{"command": "printf " + secret}))
	for i := 0; i < 20; i++ {
		h.Call(t, "poll_session", map[string]any{"session_id": r.ID})
	}
	h.Client.Close()
	h.Stop(t)
	return h.Logs.String(), r.ID
}
