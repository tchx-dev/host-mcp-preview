package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
	"testing"
)

func TestSearchFiles(t *testing.T) {
	f := testFS(t)
	must(t, f.Write("a", "hello"))
	v, e := SearchFiles(f, SearchFilesInput{Query: "hello"})
	must(t, e)
	r := v.([]rootfs.Match)
	if len(r) != 1 || r[0].Line != 1 || r[0].Path != "a" {
		t.Fatal(v)
	}
	_, e = SearchFiles(f, SearchFilesInput{})
	bad(t, e)
}
