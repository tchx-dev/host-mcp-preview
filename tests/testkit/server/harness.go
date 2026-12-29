//go:build e2e

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

type Harness struct {
	Ctx      context.Context
	Client   *mcp.ClientSession
	Root     string
	Endpoint string
	cmd      *exec.Cmd
	done     chan error
	stopped  bool
	Logs     bytes.Buffer
}

func Start(t *testing.T, disabled string) *Harness {
	t.Helper()
	bin := os.Getenv("HOST_MCP_E2E_BINARY")
	if bin == "" {
		t.Fatal("HOST_MCP_E2E_BINARY is required")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	Ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	h := &Harness{Ctx: Ctx, Root: t.TempDir(), done: make(chan error, 1)}
	h.cmd = exec.Command(bin)
	h.cmd.Env = append(os.Environ(), "HOST_MCP_AUTH_MODE=none", "HOST_MCP_LISTEN="+addr, "HOST_MCP_ROOT="+h.Root, "HOST_MCP_DISABLED_TOOLS="+disabled, "HOST_MCP_LOG_LEVEL=info", "HOST_MCP_LOG_FORMAT=json")
	h.cmd.Stdout = os.Stderr
	h.cmd.Stderr = &h.Logs
	if err = h.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { h.done <- h.cmd.Wait() }()
	t.Cleanup(func() {
		if h.Client != nil {
			h.Client.Close()
		}
		if !h.stopped {
			h.Stop(t)
		}
	})
	url := "http://" + addr
	h.Endpoint = url + "/mcp"
	httpClient := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(5 * time.Second)
	for {
		r, e := httpClient.Get(url + "/healthz")
		if e == nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				break
			}
		}
		select {
		case e := <-h.done:
			h.stopped = true
			t.Fatalf("server exited: %v", e)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("health timeout")
		}
		time.Sleep(20 * time.Millisecond)
	}
	c := mcp.NewClient(&mcp.Implementation{Name: "host-mcp-e2e", Version: "1"}, nil)
	h.Client, err = c.Connect(Ctx, &mcp.StreamableClientTransport{Endpoint: url + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
func (h *Harness) Stop(t *testing.T) {
	t.Helper()
	h.stopped = true
	if e := h.cmd.Process.Signal(os.Interrupt); e != nil {
		t.Error(e)
	}
	select {
	case e := <-h.done:
		if e != nil {
			t.Error(e)
		}
	case <-time.After(12 * time.Second):
		h.cmd.Process.Kill()
		<-h.done
		t.Error("shutdown timeout")
	}
}
func (h *Harness) Call(t *testing.T, name string, args map[string]any) any {
	t.Helper()
	r, e := h.Client.CallTool(h.Ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if e != nil || r == nil || r.IsError {
		t.Fatalf("%s: %v %v", name, r, e)
	}
	return r.StructuredContent
}
func (h *Harness) Reject(t *testing.T, name string, args map[string]any) {
	t.Helper()
	r, e := h.Client.CallTool(h.Ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if e == nil && (r == nil || !r.IsError) {
		t.Fatalf("%s unexpectedly succeeded", name)
	}
}
func Decode[T any](t *testing.T, v any) T {
	t.Helper()
	var out T
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &out); e != nil {
		t.Fatal(e)
	}
	return out
}

type args = map[string]any
