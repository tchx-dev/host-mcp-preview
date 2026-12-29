package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
	"testing"
)

func TestListDirectory(t *testing.T) {
	f := testFS(t)
	must(t, f.Write("a", "x"))
	v, e := ListDirectory(f, ListDirectoryInput{Path: "."})
	must(t, e)
	if len(v.([]rootfs.Entry)) != 1 || v.([]rootfs.Entry)[0].Name != "a" {
		t.Fatal(v)
	}
	_, e = ListDirectory(f, ListDirectoryInput{Path: "missing"})
	bad(t, e)
}
