package filesystemtools

import (
	"testing"
)

func TestWriteFile(t *testing.T) {
	f := testFS(t)
	_, e := WriteFile(f, WriteFileInput{"dir/a", "hello"})
	must(t, e)
	v, e := f.Read("dir/a")
	must(t, e)
	if v != "hello" {
		t.Fatal(v)
	}
	_, e = WriteFile(f, WriteFileInput{"../outside", "x"})
	bad(t, e)
}
