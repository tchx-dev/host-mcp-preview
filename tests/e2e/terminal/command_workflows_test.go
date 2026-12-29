//go:build e2e

package terminal_test

import (
	"fmt"
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTerminalBuild(t *testing.T) {
	h := server.Start(t, "")
	goBin, e := exec.LookPath("go")
	if e != nil {
		t.Fatal(e)
	}
	// Use a small real Go project, independent of the host-mcp source.
	h.Call(t, "write_file", map[string]any{"path": "main.go", "content": "package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"build-ok\")}\n"})
	cache := filepath.Join(h.Root, "cache")
	if e = os.Mkdir(cache, 0700); e != nil {
		t.Fatal(e)
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
	command := fmt.Sprintf("GOCACHE=%s GO111MODULE=off %s build -o demo main.go && ./demo", quote(cache), quote(goBin))
	r := run(t, h, map[string]any{"command": command, "yield_time_ms": 10})
	out := r.Output
	for i := 0; i < 25 && r.Status == "running"; i++ {
		r = poll(t, h, r.ID, r.Cursor)
		out += r.Output
	}
	if r.Status != "exited" || r.Code == nil || *r.Code != 0 || strings.TrimSpace(out) != "build-ok" {
		t.Fatal(r, out)
	}
}
