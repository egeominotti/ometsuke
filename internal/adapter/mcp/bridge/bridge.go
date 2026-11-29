// Package bridge forwards read-only Ometsuke MCP calls between stdio and loopback HTTP.
package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ErrEndpoint identifies invalid CLI input without echoing a supplied URL or credentials.
var ErrEndpoint = errors.New("the MCP server must use an http loopback URL without credentials, query or fragment")

func localURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return nil, ErrEndpoint
	}
	if strings.EqualFold(u.Hostname(), "localhost") {
		port := u.Port()
		u.Host = "127.0.0.1"
		if port != "" {
			u.Host = net.JoinHostPort(u.Host, port)
		}
	}
	ip, err := netip.ParseAddr(u.Hostname())
	if err != nil || !ip.IsLoopback() || ip.Zone() != "" {
		return nil, ErrEndpoint
	}
	return u, nil
}

// Run exposes the upstream tools on the supplied newline-delimited JSON streams.
func Run(ctx context.Context, endpoint string, in io.ReadCloser, out io.WriteCloser) error {
	u, err := localURL(endpoint)
	if err != nil {
		return err
	}
	tr := &http.Transport{DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext, ResponseHeaderTimeout: 10 * time.Second}
	defer tr.CloseIdleConnections()
	hc := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	info := &mcp.Implementation{Name: "ometsuke-stdio", Version: "1"}
	client := mcp.NewClient(info, nil)
	up, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: u.String(), HTTPClient: hc, DisableStandaloneSSE: true}, nil)
	if err != nil {
		return fmt.Errorf("Ometsuke is not answering at %s: start it with -mcp", endpoint)
	}
	defer up.Close()
	local := mcp.NewServer(info, nil)
	for tool, err := range up.Tools(ctx, nil) {
		if err != nil {
			return fmt.Errorf("Ometsuke is not answering at %s: start it with -mcp", endpoint)
		}
		if !allowedTool(tool) {
			continue
		}
		local.AddTool(tool, func(request context.Context, r *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// IOTransport detaches handler contexts from the session lifetime.
			// Forward both a client's cancellation and a bridge shutdown.
			call, cancel := context.WithCancel(request)
			defer cancel()
			stop := context.AfterFunc(ctx, cancel)
			defer stop()
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			res, err := up.CallTool(call, &mcp.CallToolParams{Name: tool.Name, Arguments: r.Params.Arguments})
			if err == nil {
				preserveNumbers(res)
			}
			return res, err
		})
	}
	return local.Run(ctx, &mcp.IOTransport{Reader: in, Writer: out})
}

func allowedTool(t *mcp.Tool) bool {
	if !protocol.Known(t.Name) || t.Annotations == nil {
		return false
	}
	if protocol.IsReadOnly(t.Name) {
		return t.Annotations.ReadOnlyHint
	}
	if protocol.IsProposal(t.Name) {
		return !t.Annotations.ReadOnlyHint && t.Annotations.DestructiveHint != nil && !*t.Annotations.DestructiveHint
	}
	return false
}

// The SDK decodes StructuredContent into any, rounding large integers to
// float64. Ometsuke sends the original JSON in its text block too. Restore
// that representation only when both projections describe the same value.
func preserveNumbers(res *mcp.CallToolResult) {
	if len(res.Content) != 1 || res.StructuredContent == nil {
		return
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		return
	}
	raw, ok := strings.CutPrefix(text.Text, protocol.Preface+"\n\n")
	if !ok {
		return
	}
	var decoded any
	if json.Unmarshal([]byte(raw), &decoded) == nil && reflect.DeepEqual(decoded, res.StructuredContent) {
		res.StructuredContent = json.RawMessage(raw)
	}
}
