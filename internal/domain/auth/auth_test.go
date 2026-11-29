package auth

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRolePermissions(t *testing.T) {
	cases := []struct {
		role Role
		perm Permission
		want bool
	}{
		{RoleViewer, PermRead, true},
		{RoleViewer, PermSeal, false},
		{RoleViewer, PermAdmin, false},
		{RoleOperator, PermRead, true},
		{RoleOperator, PermSeal, true},
		{RoleOperator, PermAdmin, false},
		{RoleAdmin, PermRead, true},
		{RoleAdmin, PermSeal, true},
		{RoleAdmin, PermAdmin, true},
		{Role("unknown"), PermRead, false},
	}
	for _, tc := range cases {
		if got := tc.role.Allows(tc.perm); got != tc.want {
			t.Errorf("%q.Allows(%q) = %v, want %v", tc.role, tc.perm, got, tc.want)
		}
	}
}

func TestParseRole(t *testing.T) {
	for _, raw := range []string{"viewer", "OPERATOR", " Admin "} {
		r, err := ParseRole(raw)
		if err != nil || !r.Valid() {
			t.Fatalf("ParseRole(%q) = (%q, %v)", raw, r, err)
		}
	}
	if _, err := ParseRole("superuser"); err == nil {
		t.Fatal("expected error for unknown role")
	}
}

func TestIdentityCheckAndAuditName(t *testing.T) {
	now := time.Date(2026, 11, 29, 4, 0, 0, 0, time.UTC)
	id := Identity{
		Subject:   "sub-123",
		Name:      "Alice",
		Email:     "alice@example.com",
		Role:      RoleOperator,
		Source:    SourceOIDC,
		ExpiresAt: now.Add(time.Hour),
	}
	if err := id.Check(now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := id.AuditName(); got != "alice@example.com" {
		t.Fatalf("AuditName() = %q, want alice@example.com", got)
	}
	expired := id
	expired.ExpiresAt = now.Add(-time.Second)
	if err := expired.Check(now); err == nil {
		t.Fatal("expected expired error")
	}
	long := Identity{Subject: strings.Repeat("a", 100), Role: RoleViewer}
	if len([]rune(long.AuditName())) != 64 {
		t.Fatalf("expected AuditName clamped to 64 runes, got %d", len([]rune(long.AuditName())))
	}
	ctx := WithIdentity(context.Background(), id)
	if got := OperatorName(ctx, "fallback"); got != "alice@example.com" {
		t.Fatalf("OperatorName = %q, want alice@example.com", got)
	}
	if got := OperatorName(context.Background(), "fallback"); got != "fallback" {
		t.Fatalf("OperatorName without identity = %q, want fallback", got)
	}
}
