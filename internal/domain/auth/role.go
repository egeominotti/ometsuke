// Package auth defines operator identities, roles and RBAC permissions.
package auth

import (
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Role governs what an authenticated user may do in Ometsuke.
type Role string

const (
	// RoleViewer may inspect the ledger, process trees, cases, policies and health.
	RoleViewer Role = "viewer"
	// RoleOperator may also seal cases, load watch policies and switch enforcement modes.
	RoleOperator Role = "operator"
	// RoleAdmin may also manage provider settings, notification channels, auth and fleet nodes.
	RoleAdmin Role = "admin"
)

// Permission names an operation class checked by RBAC.
type Permission string

const (
	PermRead  Permission = "read"
	PermSeal  Permission = "seal"
	PermAdmin Permission = "admin"
)

// ParseRole parses a role name case-insensitively.
func ParseRole(raw string) (Role, error) {
	switch Role(strings.ToLower(strings.TrimSpace(raw))) {
	case RoleViewer:
		return RoleViewer, nil
	case RoleOperator:
		return RoleOperator, nil
	case RoleAdmin:
		return RoleAdmin, nil
	default:
		return "", errs.Invalid("Unknown role", fmt.Sprintf("Role %q must be viewer, operator or admin.", raw))
	}
}

// Valid reports whether r is one of the three defined roles.
func (r Role) Valid() bool {
	return r == RoleViewer || r == RoleOperator || r == RoleAdmin
}

// Allows reports whether r grants p.
func (r Role) Allows(p Permission) bool {
	switch r {
	case RoleAdmin:
		return p == PermRead || p == PermSeal || p == PermAdmin
	case RoleOperator:
		return p == PermRead || p == PermSeal
	case RoleViewer:
		return p == PermRead
	default:
		return false
	}
}
