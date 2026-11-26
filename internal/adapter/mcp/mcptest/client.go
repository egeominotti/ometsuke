// Package mcptest connects binary-level tests to real MCP HTTP and stdio transports.
package mcptest

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Session struct{ *mcp.ClientSession }

func HTTP(t *testing.T, endpoint string) *Session {
	t.Helper()
	return connect(t, &mcp.StreamableClientTransport{Endpoint: endpoint, DisableStandaloneSSE: true})
}

func Command(t *testing.T, cmd *exec.Cmd) *Session {
	t.Helper()
	return connect(t, &mcp.CommandTransport{Command: cmd, TerminateDuration: 2 * time.Second})
}

func connect(t *testing.T, transport mcp.Transport) *Session {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "ometsuke-e2e", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return &Session{session}
}

func (s *Session) Read(ctx context.Context, name string, args any) (*mcp.CallToolResult, error) {
	return s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
}
