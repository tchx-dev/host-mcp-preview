package output

import (
	"strings"
	"testing"
)

func TestBuffer(t *testing.T) {
	b := &Buffer{}
	b.Write([]byte(strings.Repeat("x", bufferLimit+3)))
	v, c, l := b.Read(0)
	if len(v) != 65536 || c != 65539 || !l {
		t.Fatal(len(v), c, l)
	}
	v, c, l = b.Read(bufferLimit + 3)
	if v != "" || l || c != bufferLimit+3 {
		t.Fatal(v, c, l)
	}
}
