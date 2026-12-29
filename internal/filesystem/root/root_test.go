package root

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFS(t *testing.T) {
	root := t.TempDir()
	f, e := Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if _, e = Open(filepath.Join(root, "missing")); e == nil {
		t.Fatal("open")
	}
	if e = f.Write("a", "hello hello"); e != nil {
		t.Fatal(e)
	}
	if e = f.Patch("a", "hello", "x"); e == nil {
		t.Fatal("ambiguous")
	}
	if e = f.Patch("a", "", "x"); e == nil {
		t.Fatal("empty")
	}
	if e = f.Write("big", strings.Repeat("x", 1048577)); e == nil {
		t.Fatal("limit")
	}
	outside := t.TempDir()
	if e = os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(outside, filepath.Join(root, "link")); e != nil {
		t.Fatal(e)
	}
	if _, e = f.Read("link/secret"); e == nil {
		t.Fatal("escape")
	}
	if e = f.Write("link/secret", "x"); e == nil {
		t.Fatal("escape write")
	}
	if _, e = f.List("a"); e == nil {
		t.Fatal("not directory")
	}
	if _, e = f.Read("."); e == nil {
		t.Fatal("not file")
	}
	if _, e = f.Search(".", ""); e == nil {
		t.Fatal("empty search")
	}
}
