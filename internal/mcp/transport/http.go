package transport

import (
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	appauth "github.com/tchx-dev/host-mcp/internal/auth"
	"github.com/tchx-dev/host-mcp/internal/observability/logging"
	"log/slog"
	"net/http"
)

func HTTP(s *mcp.Server, logs ...*slog.Logger) http.Handler {
	return HTTPWithAuth(s, nil, logs...)
}

func HTTPWithAuth(s *mcp.Server, protection *appauth.Protection, logs ...*slog.Logger) http.Handler {
	logger := logging.Discard()
	if len(logs) > 0 {
		logger = logs[0]
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok","mcp_ready":true}`)
	})
	var handler http.Handler = mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{Logger: logging.AtLeast(logger, slog.LevelWarn).With("component", "mcp_http"), Stateless: true, JSONResponse: true, MaxRequestBodyBytes: 2 * 1024 * 1024})
	if protection != nil {
		handler = protection.Middleware(handler)
		mux.Handle("/.well-known/oauth-protected-resource/mcp", protection.Metadata)
	}
	mux.Handle("/mcp", handler)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := logging.WithRequest(r.Context())
		rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(rw, r.WithContext(ctx))
		if rw.status >= 400 {
			level := slog.LevelWarn
			if rw.status >= 500 {
				level = slog.LevelError
			}
			logger.Log(ctx, level, "http request failed", "component", "mcp_http", "event", "http.failed", "status_code", rw.status, "request_id", logging.RequestID(ctx))
		}
	})
}

// statusWriter observes the final HTTP status without buffering the response.
type statusWriter struct {
	http.ResponseWriter
	status    int
	committed bool
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *statusWriter) WriteHeader(code int) {
	if !w.committed && (code >= 200 || code == 101) {
		w.status = code
		w.committed = true
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
func (w *statusWriter) FlushError() error {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}
