package session

import "testing"

func TestSession(t *testing.T) {
	m := New()
	defer m.Close()
	s, e := m.Start("read x; printf '%s' \"$x\"", t.TempDir(), false, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Write("hello\n"); e != nil {
		t.Fatal(e)
	}
	r := s.Poll(-1, 1000)
	if r.Output != "hello" || r.Status != "exited" {
		t.Fatal(r)
	}
	r = s.Poll(2, -1)
	if r.Output != "llo" {
		t.Fatal(r)
	}
	s.Stop()
}
