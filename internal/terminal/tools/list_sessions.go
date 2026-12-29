package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
)

type ListSessionsInput struct{}

const ListSessionsName = "list_sessions"
const ListSessionsDescription = "List managed execution sessions."

func ListSessions(m *session.Manager, i ListSessionsInput) (any, error) { return m.List(), nil }
