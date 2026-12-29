package filesystemtools

import (
	"errors"
	"testing"
)

func TestResult(t *testing.T) {
	v, e := ok(nil)
	must(t, e)
	if !v.(map[string]bool)["ok"] {
		t.Fatal(v)
	}
	v, e = ok(errors.New("failure"))
	bad(t, e)
	if v.(map[string]bool)["ok"] {
		t.Fatal(v)
	}
}
