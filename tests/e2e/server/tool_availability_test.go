//go:build e2e

package server_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"testing"
)

func TestDisabledTool(t *testing.T) {
	h := server.Start(t, "write_file")
	l, e := h.Client.ListTools(h.Ctx, nil)
	if e != nil || len(l.Tools) != 9 {
		t.Fatal(l, e)
	}
	for _, v := range l.Tools {
		if v.Name == "write_file" {
			t.Fatal("visible")
		}
	}
	h.Reject(t, "write_file", map[string]any{"path": "a", "content": "x"})
}
