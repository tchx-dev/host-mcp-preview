package main

import (
	"context"
	"errors"
	appauth "github.com/tchx-dev/host-mcp/internal/auth"
	"github.com/tchx-dev/host-mcp/internal/observability/logging"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tchx-dev/host-mcp/internal/config"
	mcpserver "github.com/tchx-dev/host-mcp/internal/mcp"
)

func main() {
	if err := run(); err != nil {
		logger, e := logging.New(os.Stderr, os.Getenv("HOST_MCP_LOG_LEVEL"), os.Getenv("HOST_MCP_LOG_FORMAT"))
		if e != nil {
			logger, _ = logging.New(os.Stderr, "info", "json")
		}
		logger.Error("server failed", "component", "server", "event", "server.failed", "reason", "startup_or_shutdown_failed")
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, cfg)
}

func serve(ctx context.Context, cfg config.Config) error {
	logger, err := logging.New(os.Stderr, cfg.LogLevel, cfg.LogFormat)
	if err != nil {
		return err
	}
	logger = logger.With("service", "host-mcp")
	logger.Info("server starting", "component", "server", "event", "server.starting")
	protection, err := appauth.New(ctx, cfg.Auth)
	if err != nil {
		logger.Error("authentication setup failed", "component", "auth", "event", "auth.setup_failed")
		return err
	}
	handler, cleanup, err := mcpserver.NewHandlerWithAuth(cfg.Root, cfg.Disabled, protection, logger)
	if err != nil {
		return err
	}
	defer func() { cleanup(); logger.Info("server stopped", "component", "server", "event", "server.stopped") }()
	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	logger.Info("http listening", "component", "transport", "event", "http.listening", "address", listener.Addr().String())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
