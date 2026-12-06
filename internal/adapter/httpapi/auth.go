package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

// AuthHandler authenticates human users and service tokens for network-accessible deployments.
type AuthHandler interface {
	Authenticate(r *http.Request) (domainauth.Identity, bool)
	HandleLogin(w http.ResponseWriter, r *http.Request)
	HandleCallback(w http.ResponseWriter, r *http.Request)
	HandleLogout(w http.ResponseWriter, r *http.Request)
}

func (s *server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.auth == nil {
			next.ServeHTTP(w, r)
			return
		}
		switch r.URL.Path {
		case "/auth/login":
			s.auth.HandleLogin(w, r)
			return
		case "/auth/callback":
			s.auth.HandleCallback(w, r)
			return
		case "/auth/logout":
			if r.Method != http.MethodPost {
				http.Error(w, "POST required", http.StatusMethodNotAllowed)
				return
			}
			if crossOrigin.Check(r) != nil {
				http.Error(w, "cross-origin logout refused", http.StatusForbidden)
				return
			}
			s.auth.HandleLogout(w, r)
			return
		}
		// Fleet agent ingestion endpoints use per-node tokens instead of user sessions.
		if strings.HasPrefix(r.URL.Path, "/api/v1/fleet/") {
			next.ServeHTTP(w, r)
			return
		}
		id, ok := s.auth.Authenticate(r)
		if !ok {
			if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/mcp" {
				code := apitypes.ProblemCodeForbiddenToken
				detail := "Sign in at /auth/login or provide a valid Bearer token."
				s.writeProblem(w, r, apitypes.Problem{
					Status: http.StatusUnauthorized,
					Code:   &code,
					Title:  "Authentication required",
					Detail: &detail,
				})
				return
			}
			// Browser navigation to console assets/pages redirects to OIDC login when available.
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}
		perm := requiredPermission(r.Method, r.URL.Path)
		if !id.Role.Allows(perm) {
			code := apitypes.ProblemCodeForbiddenToken
			detail := "Your role (" + string(id.Role) + ") does not permit this operation (" + string(perm) + ")."
			s.writeProblem(w, r, apitypes.Problem{
				Status: http.StatusForbidden,
				Code:   &code,
				Title:  "Insufficient permissions",
				Detail: &detail,
			})
			return
		}
		next.ServeHTTP(w, r.WithContext(domainauth.WithIdentity(r.Context(), id)))
	})
}

func (s *server) GetAuthIdentity(ctx context.Context, _ apitypes.GetAuthIdentityRequestObject) (apitypes.GetAuthIdentityResponseObject, error) {
	var reqFE *bool
	if s.requireFourEyes {
		v := true
		reqFE = &v
	}
	if id, ok := domainauth.FromContext(ctx); ok {
		var clusters *[]string
		if len(id.AllowedClusters) > 0 {
			c := append([]string(nil), id.AllowedClusters...)
			clusters = &c
		}
		return apitypes.GetAuthIdentity200JSONResponse{
			Subject:         id.Subject,
			Name:            id.Name,
			Email:           id.Email,
			Role:            apitypes.AuthRole(id.Role),
			Source:          apitypes.AuthSource(id.Source),
			AllowedClusters: clusters,
			RequireFourEyes: reqFE,
		}, nil
	}
	return apitypes.GetAuthIdentity200JSONResponse{
		Subject:         "",
		Name:            s.operator,
		Email:           "",
		Role:            apitypes.AuthRoleAdmin,
		Source:          apitypes.AuthSourceLoopback,
		RequireFourEyes: reqFE,
	}, nil
}

func requiredPermission(method, path string) domainauth.Permission {
	// Enrollment token metadata, SSH deploy logs, and HA ledger snapshots are admin-only even on GET.
	if strings.HasPrefix(path, "/api/v1/nodes/tokens") ||
		strings.HasPrefix(path, "/api/v1/nodes/ssh-deploy") ||
		strings.HasPrefix(path, "/api/v1/admin/") {
		return domainauth.PermAdmin
	}
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return domainauth.PermRead
	}
	if path == "/mcp" {
		return domainauth.PermRead
	}
	if strings.HasPrefix(path, "/api/v1/nodes/") && strings.HasSuffix(path, "/actions") {
		return domainauth.PermSeal
	}
	if strings.HasPrefix(path, "/api/v1/settings") ||
		strings.HasPrefix(path, "/api/v1/agent") ||
		strings.HasPrefix(path, "/api/v1/alerts/settings") ||
		strings.HasPrefix(path, "/api/v1/alerts/channels") ||
		strings.HasPrefix(path, "/api/v1/nodes") ||
		strings.HasPrefix(path, "/api/v1/audit/worm-push") {
		return domainauth.PermAdmin
	}
	return domainauth.PermSeal
}
