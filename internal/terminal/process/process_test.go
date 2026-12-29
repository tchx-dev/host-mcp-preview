package process

import (
	"bytes"
	"os/user"
	"strings"
	"testing"
)

func TestProcess(t *testing.T) {
	for _, tty := range []bool{false, true} {
		var out bytes.Buffer
		p, e := Start("printf hello", t.TempDir(), tty, &out)
		if e != nil {
			t.Fatal(e)
		}
		defer p.Input.Close()
		code, e := p.Wait(&out)
		if e != nil || code != 0 || out.String() != "hello" {
			t.Fatal(code, e, out.String())
		}
	}
	var out bytes.Buffer
	if _, e := Start("true", t.TempDir()+"/missing", false, &out); e == nil {
		t.Fatal("invalid cwd")
	}
	p, e := Start("sleep 30", t.TempDir(), false, &out)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Input.Close()
	if e = p.Kill(); e != nil {
		t.Fatal(e)
	}
	if code, e := p.Wait(&out); e == nil || code == 0 {
		t.Fatal(code, e)
	}
}

func TestUserEnvironment(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOST_MCP_TEST_SECRET", "not-for-child")
	for _, tty := range []bool{false, true} {
		var out bytes.Buffer
		p, err := Start(`printf '%s|%s|%s|%s|%s' "$HOME" "$USER" "$LOGNAME" "$TERM" "${HOST_MCP_TEST_SECRET-unset}"`, t.TempDir(), tty, &out)
		if err != nil {
			t.Fatal(err)
		}
		code, err := p.Wait(&out)
		p.Input.Close()
		term := "dumb"
		if tty {
			term = "xterm-256color"
		}
		want := strings.Join([]string{u.HomeDir, u.Username, u.Username, term, "unset"}, "|")
		if err != nil || code != 0 || out.String() != want {
			t.Fatalf("got %q, want %q: %v", out.String(), want, err)
		}
	}
}
