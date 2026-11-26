package bridge_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	omcp "github.com/egeominotti/ometsuke/internal/adapter/mcp"
	"github.com/egeominotti/ometsuke/internal/adapter/mcp/bridge"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Read the actual stdio bytes here. Decoding StructuredContent into any in
// the SDK client itself can round an integer, hiding a forwarding regression.
func TestBridgePreservesWireIntegers(t *testing.T) {
	const value = `{"count":9223372036854775807}`
	up := sdk.NewServer(&sdk.Implementation{Name: "ometsuke", Version: "1"}, nil)
	up.AddTool(&sdk.Tool{Name: "audit_read", InputSchema: map[string]any{"type": "object"}, Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true}}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: omcp.Preface + "\n\n" + value}}, StructuredContent: json.RawMessage(value)}, nil
	})
	h := httptest.NewServer(sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return up }, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true}))
	defer h.Close()
	in, w := io.Pipe()
	r, out := io.Pipe()
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	defer w.Close()
	defer r.Close()
	go func() { defer out.Close(); bridge.Run(ctx, h.URL, in, out) }()
	lines := bufio.NewReader(r)
	send := func(v string) {
		t.Helper()
		if _, err := io.WriteString(w, v+"\n"); err != nil {
			t.Fatal(err)
		}
	}
	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`)
	if _, err := lines.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"audit_read","arguments":{}}}`)
	got, err := lines.ReadString('\n')
	if err != nil || !strings.Contains(got, `"structuredContent":`+value) {
		t.Fatalf("wire result: %s, %v", got, err)
	}
}
