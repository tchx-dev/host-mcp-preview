//go:build e2e

package server_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"testing"
)

func TestDiscovery(t *testing.T) {
	h := server.Start(t, "")
	l, e := h.Client.ListTools(h.Ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	expected := map[string]bool{"list_directory": true, "read_file": true, "write_file": true, "apply_patch": true, "search_files": true, "exec_command": true, "poll_session": true, "write_stdin": true, "terminate_session": true, "list_sessions": true}
	for _, v := range l.Tools {
		if !expected[v.Name] {
			t.Fatal(v.Name)
		}
		delete(expected, v.Name)
	}
	if len(expected) != 0 {
		t.Fatal(expected)
	}
}
