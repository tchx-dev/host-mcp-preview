package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"testing"
)

func TestListSessions(t *testing.T) {
	m := testManager(t)
	v, e := ListSessions(m, ListSessionsInput{})
	must(t, e)
	if len(v.([]session.Result)) != 0 {
		t.Fatal(v)
	}
	s, e := m.Start("sleep 30", t.TempDir(), false, 0)
	must(t, e)
	v, e = ListSessions(m, ListSessionsInput{})
	must(t, e)
	r := v.([]session.Result)
	if len(r) != 1 || r[0].SessionID != s.Poll(0, 0).SessionID {
		t.Fatal(v)
	}
}
