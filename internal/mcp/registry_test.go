package mcpserver

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"testing"
)

func TestRegistry(t *testing.T) {
	root := t.TempDir()
	f, e := rootfs.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	m := session.New()
	defer m.Close()
	s := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	register(s, map[string]bool{"read_file": true}, f, m, root)
	a, b := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, e := s.Connect(ctx, a, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer ss.Close()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, e := c.Connect(ctx, b, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer cs.Close()
	l, e := cs.ListTools(ctx, nil)
	if e != nil || len(l.Tools) != 9 {
		t.Fatal(l, e)
	}
	for _, v := range l.Tools {
		if v.Name == "read_file" {
			t.Fatal("disabled")
		}
	}
}
