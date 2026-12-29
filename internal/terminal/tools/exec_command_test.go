package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"strings"
	"testing"
)

func TestExecCommand(t *testing.T) {
	m := testManager(t)
	root := t.TempDir()
	v, e := ExecCommand(m, root, ExecCommandInput{Command: "printf hi"})
	must(t, e)
	r := v.(session.Result)
	if r.Output != "hi" || r.Status != "exited" {
		t.Fatal(r)
	}
	_, e = ExecCommand(m, root, ExecCommandInput{})
	bad(t, e)
	v, e = ExecCommand(m, root, ExecCommandInput{Command: "pwd", Cwd: "."})
	must(t, e)
	if strings.TrimSpace(v.(session.Result).Output) != root {
		t.Fatal(v)
	}
}
