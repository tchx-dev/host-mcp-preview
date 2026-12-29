package filesystemtools

import (
	"testing"
)

func TestApplyPatch(t *testing.T) {
	f := testFS(t)
	must(t, f.Write("a", "hello"))
	_, e := ApplyPatch(f, ApplyPatchInput{"a", "hello", "world"})
	must(t, e)
	v, e := f.Read("a")
	must(t, e)
	if v != "world" {
		t.Fatal(v)
	}
	_, e = ApplyPatch(f, ApplyPatchInput{"a", "missing", "x"})
	bad(t, e)
}
