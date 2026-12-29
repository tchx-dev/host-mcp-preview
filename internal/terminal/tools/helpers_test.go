package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"testing"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func bad(t *testing.T, e error) {
	t.Helper()
	if e == nil {
		t.Fatal("expected error")
	}
}
func testManager(t *testing.T) *session.Manager {
	t.Helper()
	m := session.New()
	t.Cleanup(m.Close)
	return m
}
