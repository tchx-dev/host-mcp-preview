//go:build e2e

package filesystem_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"os"
	"path/filepath"
	"testing"
)

func TestPathIsolation(t *testing.T) {
	h := server.Start(t, "")
	h.Reject(t, "write_file", map[string]any{"path": "../escape", "content": "x"})
	t.Run("symlink_escape", func(t *testing.T) {
		outside := t.TempDir()
		if e := os.WriteFile(filepath.Join(outside, "secret"), []byte("safe"), 0600); e != nil {
			t.Fatal(e)
		}
		if e := os.Symlink(outside, filepath.Join(h.Root, "link")); e != nil {
			t.Fatal(e)
		}
		h.Reject(t, "read_file", map[string]any{"path": "link/secret"})
		h.Reject(t, "write_file", map[string]any{"path": "link/secret", "content": "x"})
		b, e := os.ReadFile(filepath.Join(outside, "secret"))
		if e != nil || string(b) != "safe" {
			t.Fatal(string(b), e)
		}
	})
}
