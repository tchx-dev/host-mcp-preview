package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"testing"
)

func TestPollSession(t *testing.T) {
	m := testManager(t)
	s, e := m.Start("printf hello", t.TempDir(), false, 0)
	must(t, e)
	r := s.Poll(0, 1000)
	v, e := PollSession(m, PollSessionInput{ID: r.SessionID, Cursor: 2})
	must(t, e)
	if v.(session.Result).Output != "llo" {
		t.Fatal(v)
	}
	_, e = PollSession(m, PollSessionInput{ID: "missing"})
	bad(t, e)
}
