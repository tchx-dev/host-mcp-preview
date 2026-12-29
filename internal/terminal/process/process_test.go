package process

import (
	"bytes"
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
