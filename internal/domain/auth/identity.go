package auth

import (
	"context"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Source names how an identity was established.
type Source string

const (
	SourceLoopback Source = "loopback"
	SourceOIDC     Source = "oidc"
	SourceToken    Source = "token"
)

// Identity represents a verified human or service principal.
type Identity struct {
	Subject   string
	Name      string
	Email     string
	Role      Role
	Source    Source
	ExpiresAt time.Time
}

// Check validates that an identity is well-formed and not expired at now.
func (id Identity) Check(now time.Time) error {
	if strings.TrimSpace(id.Subject) == "" {
		return errs.Invalid("Missing subject", "An authenticated identity requires a subject.")
	}
	if !id.Role.Valid() {
		return errs.Invalid("Invalid role", "An authenticated identity requires a valid role.")
	}
	if !id.ExpiresAt.IsZero() && !now.Before(id.ExpiresAt) {
		return errs.Invalid("Session expired", "Sign in again to continue.")
	}
	return nil
}

// AuditName returns a concise, printable operator name suitable for audit seals.
func (id Identity) AuditName() string {
	base := strings.TrimSpace(id.Email)
	if base == "" {
		base = strings.TrimSpace(id.Name)
	}
	if base == "" {
		base = strings.TrimSpace(id.Subject)
	}
	clean := strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) && !unicode.IsControl(r) {
			return r
		}
		return -1
	}, base)
	clean = strings.TrimSpace(clean)
	if utf8.RuneCountInString(clean) > 64 {
		runes := []rune(clean)
		clean = string(runes[:64])
	}
	return clean
}

type contextKey struct{}

// WithIdentity attaches id to ctx.
func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

// FromContext returns the authenticated Identity in ctx, if any.
func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(contextKey{}).(Identity)
	return id, ok
}

// OperatorName returns the authenticated operator's audit name, or fallback.
func OperatorName(ctx context.Context, fallback string) string {
	if id, ok := FromContext(ctx); ok {
		if name := id.AuditName(); name != "" {
			return name
		}
	}
	return fallback
}
