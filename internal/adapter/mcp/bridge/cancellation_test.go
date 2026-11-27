package bridge_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	omcp "github.com/egeominotti/ometsuke/internal/adapter/mcp"
	"github.com/egeominotti/ometsuke/internal/adapter/mcp/bridge"
	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type stalledAudit struct {
	started, interrupted, release chan struct{}
}

func (a stalledAudit) Rows(ctx context.Context, limit int) ([]audits.Row, error) {
	if limit == 1 {
		return nil, nil
	}
	close(a.started)
	select {
	case <-ctx.Done():
		close(a.interrupted)
		return nil, ctx.Err()
	case <-a.release:
		return nil, nil
	}
}

func TestBridgeCancelsForwardedTool(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		name := "request"
		if shutdown {
			name = "session"
		}
		t.Run(name, func(t *testing.T) {
			source := stalledAudit{make(chan struct{}), make(chan struct{}), make(chan struct{})}
			h := httptest.NewServer(omcp.Handler(omcp.Uses{Audit: source}, "1", slog.New(slog.DiscardHandler)))
			defer h.Close()
			defer close(source.release)
			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			lifetime, stop := context.WithCancel(ctx)
			defer stop()
			in, requests := io.Pipe()
			defer requests.Close()
			responses, out := io.Pipe()
			defer responses.Close()
			done := make(chan error, 1)
			go func() { done <- bridge.Run(lifetime, h.URL, in, out) }()
			client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
			session, err := client.Connect(ctx, &mcp.IOTransport{Reader: responses, Writer: requests}, nil)
			if err != nil {
				t.Fatal(err)
			}
			request, cancelRequest := context.WithCancel(ctx)
			defer cancelRequest()
			returned := make(chan error, 1)
			go func() {
				_, err := session.CallTool(request, &mcp.CallToolParams{Name: "audit_read"})
				returned <- err
			}()
			select {
			case <-source.started:
			case err := <-returned:
				t.Fatalf("call returned before reaching upstream: %v", err)
			case <-ctx.Done():
				t.Fatal("call did not reach upstream")
			}
			if shutdown {
				stop()
			} else {
				cancelRequest()
			}
			select {
			case <-source.interrupted:
			case <-time.After(2 * time.Second):
				t.Fatal("upstream tool still running after cancellation")
			}
			if !shutdown {
				if err := <-returned; !errors.Is(err, context.Canceled) {
					t.Fatalf("canceled call returned %v", err)
				}
				small := &mcp.CallToolParams{Name: "audit_read", Arguments: map[string]int{"limit": 1}}
				if result, err := session.CallTool(ctx, small); err != nil || result.IsError {
					t.Fatalf("next call failed after canceling the first: %v, %v", result, err)
				}
				stop()
			}
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("bridge returned %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("bridge did not finish shutdown")
			}
			session.Close()
		})
	}
}
