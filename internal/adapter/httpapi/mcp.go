package httpapi

import (
	"net/http"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

// MCP uses POST for reads. Only this exact route may reach its read-only
// handler without a console token. All HTTP API operations retain their guard.
func (s *server) mcpRoute(mcp, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			next.ServeHTTP(w, r)
			return
		}
		if mcp == nil {
			http.NotFound(w, r)
			return
		}
		if id, ok := domainauth.FromContext(r.Context()); ok && id.ClusterScoped() {
			s.refuse(w, r, http.StatusForbidden, apitypes.ProblemCodeForbiddenToken, "MCP forbidden for cluster-scoped tenants", "Tenant cluster-scoped identities cannot invoke global MCP tools.")
			return
		}
		crossSite := strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") || crossOrigin.Check(r) != nil
		loopbackMismatch := s.auth == nil && len(r.Header.Values("Origin")) != 0 && !ownOrigin(r)
		if crossSite || loopbackMismatch {
			s.refuse(w, r, http.StatusForbidden, apitypes.ProblemCodeForbiddenOrigin, "Cross-origin request refused", "MCP accepts only local clients and same-origin pages.")
			return
		}
		mcp.ServeHTTP(w, r)
	})
}
