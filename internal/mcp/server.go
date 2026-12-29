package mcpserver

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	appauth "github.com/tchx-dev/host-mcp/internal/auth"
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
	"github.com/tchx-dev/host-mcp/internal/mcp/transport"
	"github.com/tchx-dev/host-mcp/internal/observability/logging"
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"log/slog"
	"net/http"
)

func NewHandler(root string, disabled map[string]bool, logs ...*slog.Logger) (http.Handler, func(), error) {
	return NewHandlerWithAuth(root, disabled, nil, logs...)
}

func NewHandlerWithAuth(root string, disabled map[string]bool, protection *appauth.Protection, logs ...*slog.Logger) (http.Handler, func(), error) {
	logger := logging.Discard()
	if len(logs) > 0 {
		logger = logs[0]
	}
	f, e := rootfs.Open(root)
	if e != nil {
		return nil, nil, e
	}
	m := session.New(logger)
	s := mcp.NewServer(&mcp.Implementation{Name: "host-mcp", Version: "0.1.0-dev"}, &mcp.ServerOptions{Instructions: serverInstructions, Logger: logging.AtLeast(logger, slog.LevelWarn).With("component", "mcp_sdk")})
	register(s, disabled, f, m, root, logger)
	registerContext(s)
	return transport.HTTPWithAuth(s, protection, logger), func() { m.Close(); f.Close() }, nil
}
