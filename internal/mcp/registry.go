package mcpserver

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
	"github.com/tchx-dev/host-mcp/internal/filesystem/tools"
	"github.com/tchx-dev/host-mcp/internal/observability/logging"
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"github.com/tchx-dev/host-mcp/internal/terminal/tools"
	"log/slog"
	"time"
)

func add[I any](s *mcp.Server, disabled map[string]bool, name, desc string, logger *slog.Logger, fn func(I) (any, error)) {
	if disabled[name] {
		return
	}
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc}, func(ctx context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, any, error) {
		start := time.Now()
		v, e := fn(in)
		logTool(ctx, logger, name, in, v, e, time.Since(start))
		return nil, v, e
	})
}
func register(s *mcp.Server, disabled map[string]bool, f *rootfs.FS, m *session.Manager, root string, logs ...*slog.Logger) {
	logger := logging.Discard()
	if len(logs) > 0 {
		logger = logs[0]
	}
	add(s, disabled, filesystemtools.ListDirectoryName, filesystemtools.ListDirectoryDescription, logger, func(i filesystemtools.ListDirectoryInput) (any, error) { return filesystemtools.ListDirectory(f, i) })
	add(s, disabled, filesystemtools.ReadFileName, filesystemtools.ReadFileDescription, logger, func(i filesystemtools.ReadFileInput) (any, error) { return filesystemtools.ReadFile(f, i) })
	add(s, disabled, filesystemtools.WriteFileName, filesystemtools.WriteFileDescription, logger, func(i filesystemtools.WriteFileInput) (any, error) { return filesystemtools.WriteFile(f, i) })
	add(s, disabled, filesystemtools.ApplyPatchName, filesystemtools.ApplyPatchDescription, logger, func(i filesystemtools.ApplyPatchInput) (any, error) { return filesystemtools.ApplyPatch(f, i) })
	add(s, disabled, filesystemtools.SearchFilesName, filesystemtools.SearchFilesDescription, logger, func(i filesystemtools.SearchFilesInput) (any, error) { return filesystemtools.SearchFiles(f, i) })
	add(s, disabled, terminaltools.ExecCommandName, terminaltools.ExecCommandDescription, logger, func(i terminaltools.ExecCommandInput) (any, error) { return terminaltools.ExecCommand(m, root, i) })
	add(s, disabled, terminaltools.PollSessionName, terminaltools.PollSessionDescription, logger, func(i terminaltools.PollSessionInput) (any, error) { return terminaltools.PollSession(m, i) })
	add(s, disabled, terminaltools.WriteStdinName, terminaltools.WriteStdinDescription, logger, func(i terminaltools.WriteStdinInput) (any, error) { return terminaltools.WriteStdin(m, i) })
	add(s, disabled, terminaltools.TerminateSessionName, terminaltools.TerminateSessionDescription, logger, func(i terminaltools.TerminateSessionInput) (any, error) { return terminaltools.TerminateSession(m, i) })
	add(s, disabled, terminaltools.ListSessionsName, terminaltools.ListSessionsDescription, logger, func(i terminaltools.ListSessionsInput) (any, error) { return terminaltools.ListSessions(m, i) })
}
