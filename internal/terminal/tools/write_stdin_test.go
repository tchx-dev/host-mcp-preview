package terminaltools

import (
	"testing"
)

func TestWriteStdin(t *testing.T) {
	m := testManager(t)
	s, e := m.Start("read x; printf '%s' \"$x\"", t.TempDir(), false, 0)
	must(t, e)
	_, e = WriteStdin(m, WriteStdinInput{s.Poll(0, 0).SessionID, "hello\n"})
	must(t, e)
	if r := s.Poll(0, 1000); r.Output != "hello" {
		t.Fatal(r)
	}
	_, e = WriteStdin(m, WriteStdinInput{"missing", "x"})
	bad(t, e)
}
