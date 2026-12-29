package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
	"testing"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func bad(t *testing.T, e error) {
	t.Helper()
	if e == nil {
		t.Fatal("expected error")
	}
}
func testFS(t *testing.T) *rootfs.FS {
	t.Helper()
	f, e := rootfs.Open(t.TempDir())
	must(t, e)
	t.Cleanup(func() { must(t, f.Close()) })
	return f
}
