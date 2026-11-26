package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestBridgeDispatchBeforeConfiguration(t *testing.T) {
	readEnv := func(string) string { t.Fatal("bridge read the environment"); return "" }
	var out bytes.Buffer
	code := run([]string{"mcp-stdio", "-server", "http://user:CANARY@example.com/mcp"}, readEnv, nil, nil, &out, &out)
	if code != 2 || !strings.Contains(out.String(), "loopback") || strings.Contains(out.String(), "CANARY") {
		t.Fatalf("code %d: %s", code, out.String())
	}
}
