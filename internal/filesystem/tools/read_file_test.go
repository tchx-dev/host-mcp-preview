package filesystemtools

import (
	"testing"
)

func TestReadFile(t *testing.T) {
	f := testFS(t)
	must(t, f.Write("a", "hello"))
	v, e := ReadFile(f, ReadFileInput{"a"})
	must(t, e)
	if v.(map[string]string)["content"] != "hello" {
		t.Fatal(v)
	}
	_, e = ReadFile(f, ReadFileInput{"../outside"})
	bad(t, e)
}
