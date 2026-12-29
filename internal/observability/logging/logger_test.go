package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestLogger(t *testing.T) {
	for _, level := range []string{"debug", "info", "warn", "error"} {
		var b bytes.Buffer
		l, e := New(&b, level, "json")
		if e != nil {
			t.Fatal(e)
		}
		l.Debug("debug")
		l.Info("info")
		l.Warn("warn")
		l.Error("error")
		lines := strings.Split(strings.TrimSpace(b.String()), "\n")
		want := map[string]int{"debug": 4, "info": 3, "warn": 2, "error": 1}[level]
		if len(lines) != want {
			t.Fatal(level, lines)
		}
		for _, line := range lines {
			if !json.Valid([]byte(line)) {
				t.Fatal(line)
			}
		}
	}
	var b bytes.Buffer
	l, e := New(&b, "", "text")
	if e != nil {
		t.Fatal(e)
	}
	l.Info("hello")
	if !strings.Contains(b.String(), "level=INFO") {
		t.Fatal(b.String())
	}
	for _, v := range [][2]string{{"bad", "json"}, {"info", "bad"}} {
		if _, e := New(&b, v[0], v[1]); e == nil {
			t.Fatal(v)
		}
	}
	ctx := WithRequest(context.Background())
	if RequestID(ctx) == "" || RequestID(ctx) == RequestID(WithRequest(ctx)) {
		t.Fatal("request ID")
	}
}
