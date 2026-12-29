package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTools(t *testing.T) {
	h, closeAll, e := NewHandler(t.TempDir(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer closeAll()
	srv := httptest.NewServer(h)
	defer srv.Close()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	ctx := context.Background()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	s, e := c.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	l, e := s.ListTools(ctx, nil)
	if e != nil || len(l.Tools) != 10 {
		t.Fatalf("tools: %v %v", l, e)
	}
	call := func(name string, args map[string]any) any {
		t.Helper()
		r, e := s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if e != nil || r.IsError {
			t.Fatalf("%s: %v %v", name, r, e)
		}
		return r.StructuredContent
	}
	obj := func(v any) map[string]any {
		b, _ := json.Marshal(v)
		var m map[string]any
		json.Unmarshal(b, &m)
		return m
	}
	call("write_file", map[string]any{"path": "a.txt", "content": "hello"})
	call("list_directory", map[string]any{"path": "."})
	if obj(call("read_file", map[string]any{"path": "a.txt"}))["content"] != "hello" {
		t.Fatal("read")
	}
	call("apply_patch", map[string]any{"path": "a.txt", "old_text": "hello", "new_text": "world"})
	if obj(call("read_file", map[string]any{"path": "a.txt"}))["content"] != "world" {
		t.Fatal("patch")
	}
	call("search_files", map[string]any{"query": "world"})
	r := obj(call("exec_command", map[string]any{"command": "printf short"}))
	if r["output"] != "short" || r["status"] != "exited" {
		t.Fatal(r)
	}
	r = obj(call("exec_command", map[string]any{"command": "read x; printf '%s' \"$x\"", "yield_time_ms": 10}))
	id := r["session_id"]
	if r["status"] != "running" {
		t.Fatal(r)
	}
	call("write_stdin", map[string]any{"session_id": id, "chars": "hello\n"})
	r = obj(call("poll_session", map[string]any{"session_id": id, "yield_time_ms": 1000}))
	if r["output"] != "hello" || r["status"] != "exited" {
		t.Fatal(r)
	}
	r = obj(call("exec_command", map[string]any{"command": "sleep 30", "yield_time_ms": 10}))
	call("list_sessions", map[string]any{})
	r = obj(call("terminate_session", map[string]any{"session_id": r["session_id"]}))
	if r["status"] != "terminated" {
		t.Fatal(r)
	}
	r = obj(call("exec_command", map[string]any{"command": "printf tty", "tty": true}))
	if r["output"] != "tty" {
		t.Fatal(r)
	}
	r = obj(call("exec_command", map[string]any{"command": "sleep 30", "timeout_ms": 50, "yield_time_ms": 10}))
	time.Sleep(100 * time.Millisecond)
	r = obj(call("poll_session", map[string]any{"session_id": r["session_id"], "yield_time_ms": 1000}))
	if r["status"] != "timed_out" {
		t.Fatal(r)
	}
}

func TestDisabledTools(t *testing.T) {
	h, cleanup, err := NewHandler(t.TempDir(), map[string]bool{"write_file": true})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()
	ctx := context.Background()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	s, err := c.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l, err := s.ListTools(ctx, nil)
	if err != nil || len(l.Tools) != 9 {
		t.Fatal(l, err)
	}
	for _, tool := range l.Tools {
		if tool.Name == "write_file" {
			t.Fatal("disabled tool visible")
		}
	}
	r, err := s.CallTool(ctx, &mcp.CallToolParams{Name: "write_file", Arguments: map[string]any{"path": "a", "content": "x"}})
	if err == nil && (r == nil || !r.IsError) {
		t.Fatal("disabled tool callable")
	}
}

func TestSDKAndHTTPFailureLogging(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	h, cleanup, err := NewHandler(t.TempDir(), nil, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	r := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},"io.modelcontextprotocol/clientInfo":{"name":"test","version":"1"}}}}`))
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("MCP-Protocol-Version", "2026-07-28")
	r.Header.Set("Mcp-Method", "ping")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	t.Log(w.Code, w.Body.String(), logs.String())
	if strings.Contains(logs.String(), `"level":"INFO"`) {
		t.Fatal("unexpected routine SDK logs", logs.String())
	}
	if !strings.Contains(logs.String(), `"component":"mcp_sdk"`) || !strings.Contains(logs.String(), `"level":"ERROR"`) {
		t.Fatal("missing SDK error", logs.String())
	}
	logs.Reset()
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader("invalid")))
	if w.Code < 400 || !strings.Contains(logs.String(), `"event":"http.failed"`) {
		t.Fatal(w.Code, logs.String())
	}
}
