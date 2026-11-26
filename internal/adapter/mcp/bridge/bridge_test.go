package bridge_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/bridge"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestBridgeForwardsReadToolsAndErrors(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	up := mcp.NewServer(&mcp.Implementation{Name: "ometsuke", Version: "test"}, nil)
	for _, name := range []string{"ledger_entry", "case_read", "unexpected_mutation"} {
		up.AddTool(&mcp.Tool{Name: name, Description: "test", InputSchema: map[string]any{"type": "object"}, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}}, func(_ context.Context, r *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{IsError: r.Params.Name == "case_read", StructuredContent: map[string]any{"id": "123"}, Content: []mcp.Content{&mcp.TextContent{Text: string(r.Params.Arguments)}}}, nil
		})
	}
	httpServer := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return up }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true}))
	defer httpServer.Close()
	in, requests := io.Pipe()
	responses, out := io.Pipe()
	t.Cleanup(func() { in.Close(); requests.Close(); responses.Close(); out.Close() })
	done := make(chan error, 1)
	go func() { done <- bridge.Run(ctx, httpServer.URL+"/mcp", in, out) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil)
	sess, err := client.Connect(ctx, &mcp.IOTransport{Reader: responses, Writer: requests}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tools, err := sess.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 2 {
		t.Fatalf("tools %+v, %v", tools, err)
	}
	for _, name := range []string{"ledger_entry", "case_read"} {
		got, err := sess.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: map[string]any{"id": "123"}})
		if err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(got.StructuredContent)
		if string(data) != `{"id":"123"}` || got.IsError != (name == "case_read") || len(got.Content) != 1 || got.Content[0].(*mcp.TextContent).Text != string(data) {
			t.Fatalf("%s: %+v", name, got)
		}
	}
	sess.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestBridgeRefusesExternalEndpoints(t *testing.T) {
	for _, ep := range []string{"http://example.com/mcp", "https://127.0.0.1/mcp", "http://user:CANARY@127.0.0.1/mcp", "http://localhost/mcp?key=CANARY"} {
		err := bridge.Run(t.Context(), ep, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "loopback") || strings.Contains(err.Error(), "CANARY") {
			t.Errorf("%q: %v", ep, err)
		}
	}
}
func TestBridgeDeadEndpoint(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	s.Close()
	ep := s.URL + "/mcp"
	err := bridge.Run(t.Context(), ep, nil, nil)
	if err == nil || err.Error() != "Ometsuke is not answering at "+ep+": start it with -mcp" {
		t.Fatalf("%v", err)
	}
}
