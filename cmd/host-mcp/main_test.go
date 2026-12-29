package main

import (
	"context"
	appauth "github.com/tchx-dev/host-mcp/internal/auth"
	"github.com/tchx-dev/host-mcp/internal/config"
	"testing"
)

func TestRunInvalidConfig(t *testing.T) {
	t.Setenv("HOST_MCP_LISTEN", "invalid")
	if run() == nil {
		t.Fatal("expected configuration error")
	}
}
func TestServe(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := serve(ctx, config.Config{Auth: appauth.Config{Mode: "none"}, Listen: "127.0.0.1:0", Root: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if err := serve(context.Background(), config.Config{Auth: appauth.Config{Mode: "none"}, Listen: "invalid", Root: t.TempDir()}); err == nil {
		t.Fatal("expected listen error")
	}
	if err := serve(context.Background(), config.Config{Auth: appauth.Config{Mode: "none"}, Listen: "127.0.0.1:0", Root: t.TempDir() + "/missing"}); err == nil {
		t.Fatal("expected root error")
	}
}
