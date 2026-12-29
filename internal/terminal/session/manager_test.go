package session

import (
	"strings"
	"testing"
)

func TestManager(t *testing.T) {
	m := New()
	defer m.Close()
	root := t.TempDir()
	if _, e := m.Start("", root, false, 0); e == nil {
		t.Fatal("empty")
	}
	if _, e := m.Start("true", root, false, -1); e == nil {
		t.Fatal("timeout")
	}
	if _, e := m.Get("missing"); e == nil {
		t.Fatal("missing")
	}
	s, e := m.Start("exit 7", root, false, 0)
	if e != nil {
		t.Fatal(e)
	}
	r := s.Poll(0, 1000)
	if r.ExitCode == nil || *r.ExitCode != 7 {
		t.Fatal(r)
	}
	if e = s.Write(strings.Repeat("x", 65537)); e == nil {
		t.Fatal("input limit")
	}
	m.Close()
	if _, e = m.Start("true", root, false, 0); e == nil {
		t.Fatal("closed")
	}
}
