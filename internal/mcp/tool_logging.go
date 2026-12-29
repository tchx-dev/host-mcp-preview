package mcpserver

import (
	"context"
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
	fs "github.com/tchx-dev/host-mcp/internal/filesystem/tools"
	"github.com/tchx-dev/host-mcp/internal/observability/logging"
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	term "github.com/tchx-dev/host-mcp/internal/terminal/tools"
	"log/slog"
	"time"
)

func logTool(ctx context.Context, l *slog.Logger, name string, in, out any, err error, d time.Duration) {
	component := "filesystem"
	level := slog.LevelInfo
	attrs := []any{"event", "tool.completed", "tool", name, "tool_call_id", logging.ID(), "duration_ms", d.Milliseconds()}
	if id := logging.RequestID(ctx); id != "" {
		attrs = append(attrs, "request_id", id)
	}
	switch v := in.(type) {
	case term.ExecCommandInput:
		component = "terminal"
		level = slog.LevelDebug
	case term.PollSessionInput:
		component = "terminal"
		level = slog.LevelDebug
		attrs = append(attrs, "cursor", v.Cursor)
	case term.ListSessionsInput:
		component = "terminal"
		level = slog.LevelDebug
	case term.WriteStdinInput:
		component = "terminal"
		attrs = append(attrs, "input_bytes", len(v.Chars))
	case term.TerminateSessionInput:
		component = "terminal"
	case fs.WriteFileInput:
		attrs = append(attrs, "bytes_written", len(v.Content))
	}
	attrs = append(attrs, "component", component)
	if err != nil {
		level = slog.LevelWarn
		attrs = append(attrs, "status", "failed", "reason", "tool_rejected_or_failed")
	} else {
		attrs = append(attrs, "status", "success")
		switch v := out.(type) {
		case []rootfs.Entry:
			attrs = append(attrs, "entries", len(v))
		case []rootfs.Match:
			attrs = append(attrs, "matches", len(v))
		case map[string]string:
			attrs = append(attrs, "bytes_read", len(v["content"]))
		case session.Result:
			attrs = append(attrs, "session_id", v.SessionID, "session_status", v.Status, "output_bytes", len(v.Output), "next_cursor", v.NextCursor)
		case []session.Result:
			attrs = append(attrs, "sessions", len(v))
		}
	}
	l.Log(ctx, level, "tool completed", attrs...)
}
