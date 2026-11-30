package bootstrap

import (
	"strings"
	"testing"
)

func TestValidateListenWithAuth(t *testing.T) {
	// Non-loopback without auth must be refused.
	if err := validateListenWithAuth("0.0.0.0:7070", AuthConfig{Mode: "loopback"}); err == nil {
		t.Fatal("expected refusal for non-loopback without auth")
	}
	// Non-loopback with auth but without TLS or allow-insecure-http must be refused.
	if err := validateListenWithAuth("0.0.0.0:7070", AuthConfig{Mode: "token"}); err == nil {
		t.Fatal("expected refusal for non-loopback without TLS")
	}
	// Non-loopback with auth + TLS is allowed.
	if err := validateListenWithAuth("0.0.0.0:7070", AuthConfig{Mode: "token", TLSCert: "c.pem", TLSKey: "k.pem"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Non-loopback with auth + allow-insecure-http is allowed.
	if err := validateListenWithAuth("0.0.0.0:7070", AuthConfig{Mode: "oidc", AllowInsecureHTTP: true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseStaticTokens(t *testing.T) {
	toks, err := parseStaticTokens("secret1:admin:alice@acme.io, secret2:viewer:ci-bot")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 2 || toks[0].Identity.Role != "admin" || toks[1].Identity.Subject != "ci-bot" {
		t.Fatalf("unexpected tokens: %+v", toks)
	}
	if _, err := parseStaticTokens("badformat"); err == nil {
		t.Fatal("expected error for malformed token entry")
	}
	if _, err := parseStaticTokens("tok:root:bob"); err == nil || !strings.Contains(err.Error(), "Unknown role") {
		t.Fatalf("expected unknown role error, got %v", err)
	}

	// Valid cluster-scoped and explicit wildcard 4-part tokens.
	scoped, err := parseStaticTokens("tok3:admin:eu-ops:prod-eu|staging-eu, tok4:admin:global:*")
	if err != nil {
		t.Fatalf("unexpected error for valid 4-part tokens: %v", err)
	}
	if len(scoped) != 2 || len(scoped[0].Identity.AllowedClusters) != 2 || !scoped[0].Identity.ClusterScoped() {
		t.Fatalf("unexpected scoped token: %+v", scoped[0].Identity)
	}
	if scoped[1].Identity.ClusterScoped() || len(scoped[1].Identity.AllowedClusters) != 0 {
		t.Fatalf("expected explicit wildcard '*' to be global, got %+v", scoped[1].Identity)
	}

	// Empty or delimiter-only cluster specifications MUST fail closed instead of opening global access.
	for _, bad := range []string{
		"tok:admin:alice:",
		"tok:admin:alice:   ",
		"tok:admin:alice:|",
		"tok:admin:alice:;;",
		"tok:admin:alice: | ; ",
		"tok:admin:alice:prod-eu|*",
	} {
		if _, err := parseStaticTokens(bad); err == nil {
			t.Fatalf("expected error for malformed cluster scope %q, got nil", bad)
		}
	}
}
