package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/mcptest"
)

func TestBridgeDispatchBeforeConfiguration(t *testing.T) {
	readEnv := func(string) string { t.Fatal("bridge read the environment"); return "" }
	var out bytes.Buffer
	code := run([]string{"mcp-stdio", "-server", "http://user:CANARY@example.com/mcp"}, readEnv, nil, nil, &out, &out)
	if code != 2 || !strings.Contains(out.String(), "loopback") || strings.Contains(out.String(), "CANARY") {
		t.Fatalf("code %d: %s", code, out.String())
	}
}

type failingStdout struct {
	err error
}

func (w failingStdout) Write([]byte) (int, error) { return 0, w.err }

func TestBridgeReportsStdoutFailureWithClientInputOpen(t *testing.T) {
	address := mcptest.AuditServer(t, "synthetic")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	in, requests := io.Pipe()
	defer requests.Close()
	original := errors.New("stdout failure")
	done := make(chan error, 1)
	go func() { done <- bridgeStdio(ctx, address, in, failingStdout{original}) }()
	if _, err := io.WriteString(requests, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"fixture","version":"1"}}}`+"\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, original) {
			t.Fatalf("lost stdout failure: %v", err)
		}
	case <-time.After(2 * time.Second):
		cancel()
		<-done
		t.Fatal("still waiting for input after stdout failed")
	}
}
