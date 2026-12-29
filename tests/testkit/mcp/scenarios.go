//go:build deployment

package mcpclient

import (
	"context"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"os"
	"strings"
	"testing"
	"time"
)

func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	if _, err := os.Stat("/client"); err != nil {
		t.Skip("container client only")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	c := mcp.NewClient(&mcp.Implementation{Name: "deployment-test", Version: "1"}, nil)
	for i := 0; i < 30; i++ {
		s, e := c.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: "http://127.0.0.1:8080/mcp"}, nil)
		if e == nil {
			t.Cleanup(func() { s.Close() })
			return s
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("connection failed")
	return nil
}
func call(t *testing.T, s *mcp.ClientSession, name string, a map[string]any) any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r, e := s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: a})
	if e != nil || r == nil || r.IsError {
		t.Fatalf("%s: %v %v", name, r, e)
	}
	return r.StructuredContent
}

type args = map[string]any

func result(t *testing.T, v any) map[string]any {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	var r map[string]any
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	return r
}
func Health(t *testing.T) {
	s := connect(t)
	l, e := s.ListTools(context.Background(), nil)
	if e != nil || len(l.Tools) != 10 {
		t.Fatal(l, e)
	}
}
func Tools(t *testing.T) {
	s := connect(t)
	call(t, s, "write_file", args{"path": "a.txt", "content": "SECRET_DEPLOYMENT"})
	if result(t, call(t, s, "read_file", args{"path": "a.txt"}))["content"] != "SECRET_DEPLOYMENT" {
		t.Fatal("read")
	}
	call(t, s, "apply_patch", args{"path": "a.txt", "old_text": "SECRET_DEPLOYMENT", "new_text": "world"})
	if result(t, call(t, s, "read_file", args{"path": "a.txt"}))["content"] != "world" {
		t.Fatal("patch")
	}
	for _, name := range []string{"list_directory", "search_files"} {
		a := args{"path": "."}
		if name == "search_files" {
			a["query"] = "world"
		}
		b, _ := json.Marshal(call(t, s, name, a))
		if !strings.Contains(string(b), "a.txt") {
			t.Fatal(name, string(b))
		}
	}
	r := result(t, call(t, s, "exec_command", args{"command": "printf ready; read x; printf '%s' \"$x\"", "yield_time_ms": 20}))
	id := r["session_id"]
	if r["status"] != "running" {
		t.Fatal(r)
	}
	call(t, s, "write_stdin", args{"session_id": id, "chars": "hello\n"})
	r = result(t, call(t, s, "poll_session", args{"session_id": id, "yield_time_ms": 1000}))
	if r["status"] != "exited" || r["output"] != "readyhello" {
		t.Fatal(r)
	}
	r = result(t, call(t, s, "exec_command", args{"command": "sleep 30", "yield_time_ms": 10}))
	id = r["session_id"]
	b, _ := json.Marshal(call(t, s, "list_sessions", args{}))
	if !strings.Contains(string(b), id.(string)) {
		t.Fatal("list")
	}
	r = result(t, call(t, s, "terminate_session", args{"session_id": id}))
	if r["status"] != "terminated" {
		t.Fatal(r)
	}
}
func Load(t *testing.T) {
	s := connect(t)
	call(t, s, "write_file", args{"path": "load.txt", "content": "load"})
	for i := 0; i < 500; i++ {
		call(t, s, "write_file", args{"path": "load.txt", "content": "load"})
		call(t, s, "read_file", args{"path": "load.txt"})
		call(t, s, "list_directory", args{"path": "."})
		call(t, s, "search_files", args{"path": ".", "query": "load"})
	}
	for i := 0; i < 100; i++ {
		r := result(t, call(t, s, "exec_command", args{"command": "printf ok"}))
		if r["status"] != "exited" {
			t.Fatal(r)
		}
		for j := 0; j < 30; j++ {
			call(t, s, "poll_session", args{"session_id": r["session_id"]})
		}
	}
	call(t, s, "read_file", args{"path": "load.txt"})
}
