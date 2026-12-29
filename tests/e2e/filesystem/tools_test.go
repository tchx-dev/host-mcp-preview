//go:build e2e

package filesystem_test

import (
	server "github.com/tchx-dev/host-mcp/tests/testkit/server"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilesystemTools(t *testing.T) {
	h := server.Start(t, "")
	t.Run("write_file", func(t *testing.T) {
		h.Call(t, "write_file", map[string]any{"path": "dir/a.txt", "content": "hello"})
		b, e := os.ReadFile(filepath.Join(h.Root, "dir/a.txt"))
		if e != nil || string(b) != "hello" {
			t.Fatal(string(b), e)
		}
	})
	t.Run("list_directory", func(t *testing.T) {
		v := server.Decode[[]struct {
			Name      string
			Directory bool
		}](t, h.Call(t, "list_directory", map[string]any{"path": "."}))
		if len(v) != 1 || v[0].Name != "dir" || !v[0].Directory {
			t.Fatal(v)
		}
	})
	t.Run("read_file", func(t *testing.T) {
		v := server.Decode[map[string]string](t, h.Call(t, "read_file", map[string]any{"path": "dir/a.txt"}))
		if v["content"] != "hello" {
			t.Fatal(v)
		}
	})
	t.Run("apply_patch", func(t *testing.T) {
		h.Call(t, "apply_patch", map[string]any{"path": "dir/a.txt", "old_text": "hello", "new_text": "world"})
		b, e := os.ReadFile(filepath.Join(h.Root, "dir/a.txt"))
		if e != nil || string(b) != "world" {
			t.Fatal(string(b), e)
		}
	})
	t.Run("search_files", func(t *testing.T) {
		v := server.Decode[[]struct {
			Path string
			Line int
			Text string
		}](t, h.Call(t, "search_files", map[string]any{"query": "world"}))
		if len(v) != 1 || v[0].Path != "dir/a.txt" || v[0].Line != 1 || v[0].Text != "world" {
			t.Fatal(v)
		}
	})
	t.Run("errors", func(t *testing.T) {
		h.Reject(t, "read_file", map[string]any{"path": "missing"})

		h.Reject(t, "apply_patch", map[string]any{"path": "dir/a.txt", "old_text": "missing", "new_text": "x"})
		h.Reject(t, "search_files", map[string]any{"query": ""})
		h.Reject(t, "list_directory", map[string]any{"path": "missing"})
		h.Reject(t, "write_file", map[string]any{"path": "big", "content": strings.Repeat("x", 1048577)})
	})
}
