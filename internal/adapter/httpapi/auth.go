package httpapi

import (
	"encoding/json"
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
			if strings.HasPrefix(r.URL.Path, "/api/") {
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
		if r.URL.Path == "/api/v1/auth/me" && r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"subject": id.Subject,
				"name":    id.Name,
				"email":   id.Email,
				"role":    string(id.Role),
				"source":  string(id.Source),
			})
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

func requiredPermission(method, path string) domainauth.Permission {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return domainauth.PermRead
	}
	if strings.HasPrefix(path, "/api/v1/settings") ||
		strings.HasPrefix(path, "/api/v1/alerts/channels") ||
		strings.HasPrefix(path, "/api/v1/alerts/webhook") ||
		strings.HasPrefix(path, "/api/v1/nodes") {
		return domainauth.PermAdmin
	}
	return domainauth.PermSeal
}
