package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"testing"
)

func TestTerminateSession(t *testing.T) {
	m := testManager(t)
	s, e := m.Start("sleep 30", t.TempDir(), false, 0)
	must(t, e)
	v, e := TerminateSession(m, TerminateSessionInput{s.Poll(0, 0).SessionID})
	must(t, e)
	if v.(session.Result).Status != "terminated" {
		t.Fatal(v)
	}
	_, e = TerminateSession(m, TerminateSessionInput{"missing"})
	bad(t, e)
}
