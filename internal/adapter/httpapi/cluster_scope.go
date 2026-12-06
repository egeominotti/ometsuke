package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// checkClusterAccess ensures the authenticated caller's tenant cluster scope permits cluster.
func (s *server) checkClusterAccess(ctx context.Context, cluster string) error {
	if domainauth.ContextAllowsCluster(ctx, cluster) {
		return nil
	}
	return fmt.Errorf("%w: tenant cluster scope forbids access to cluster %q", errs.ErrSealRequired, cluster)
}

// checkNodeAccess looks up nodeID's cluster and enforces tenant cluster scope.
func (s *server) checkNodeAccess(ctx context.Context, nodeID domainfleet.NodeID) error {
	id, ok := domainauth.FromContext(ctx)
	if !ok || !id.ClusterScoped() {
		return nil
	}
	if s.fleetSvc == nil {
		return fmt.Errorf("%w: tenant cluster scope cannot verify node %q", errs.ErrSealRequired, nodeID)
	}
	node, err := s.fleetSvc.GetNode(ctx, nodeID)
	if err != nil {
		return err
	}
	if !id.AllowsCluster(node.Cluster) {
		return fmt.Errorf("%w: tenant cluster scope forbids access to node %q in cluster %q", errs.ErrSealRequired, nodeID, node.Cluster)
	}
	return nil
}

// allowedNodeSet returns the set of node IDs in the caller's allowed tenant clusters
// and true when the caller is cluster-scoped, or (nil, false) for global callers.
func (s *server) allowedNodeSet(ctx context.Context) (map[string]bool, bool) {
	id, ok := domainauth.FromContext(ctx)
	if !ok || !id.ClusterScoped() {
		return nil, false
	}
	allowed := make(map[string]bool)
	if s.fleetSvc == nil {
		return allowed, true
	}
	nodes, err := s.fleetSvc.ListNodes(ctx)
	if err != nil {
		return allowed, true
	}
	for _, n := range nodes {
		if id.AllowsCluster(n.Cluster) {
			allowed[string(n.ID)] = true
		}
	}
	return allowed, true
}

func filterEntriesByAllowedNodes(entries []ledger.Entry, allowed map[string]bool) []ledger.Entry {
	out := make([]ledger.Entry, 0, len(entries))
	for _, e := range entries {
		if allowed[strings.TrimSpace(e.Node)] {
			out = append(out, e)
		}
	}
	return out
}

func allowedNodesList(allowed map[string]bool) []string {
	out := make([]string, 0, len(allowed))
	for k := range allowed {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// filterNodesByScope restricts a slice of fleet nodes to the caller's allowed clusters.
func filterNodesByScope(ctx context.Context, nodes []domainfleet.Node) []domainfleet.Node {
	id, ok := domainauth.FromContext(ctx)
	if !ok || !id.ClusterScoped() {
		return nodes
	}
	out := make([]domainfleet.Node, 0, len(nodes))
	for _, n := range nodes {
		if id.AllowsCluster(n.Cluster) {
			out = append(out, n)
		}
	}
	return out
}

func (s *server) filterNodesPageByScope(ctx context.Context, page domainfleet.NodePage) domainfleet.NodePage {
	id, ok := domainauth.FromContext(ctx)
	if !ok || !id.ClusterScoped() {
		return page
	}
	filtered := filterNodesByScope(ctx, page.Nodes)
	summaryScoped := len(filtered) == len(page.Nodes)
	if summaryScoped {
		for _, c := range page.Summary.Clusters {
			if !id.AllowsCluster(c) {
				summaryScoped = false
				break
			}
		}
	}
	page.Nodes = filtered
	if !summaryScoped {
		if page.NextCursor != "" {
			if len(filtered) == 0 {
				page.NextCursor = ""
			} else {
				page.NextCursor = string(filtered[len(filtered)-1].ID)
			}
		}
		page.Summary = domainfleet.FleetSummary{Total: len(filtered)}
		clusters := make(map[string]bool)
		for _, n := range filtered {
			if n.Cluster != "" {
				clusters[n.Cluster] = true
			}
			if n.TunnelLive {
				page.Summary.TunnelLive++
			}
			if strings.Contains(n.CryptoSuite, "mldsa65") {
				page.Summary.PQHybrid++
			}
			switch n.Status {
			case domainfleet.StatusOnline:
				page.Summary.Online++
			case domainfleet.StatusDegraded:
				page.Summary.Degraded++
			default:
				page.Summary.Offline++
			}
		}
		clusterList := make([]string, 0, len(clusters))
		for c := range clusters {
			clusterList = append(clusterList, c)
		}
		slices.Sort(clusterList)
		page.Summary.Clusters = clusterList
	}
	return page
}

func filterTokensByScope(ctx context.Context, list []domainfleet.EnrollmentToken) []domainfleet.EnrollmentToken {
	id, ok := domainauth.FromContext(ctx)
	if !ok || !id.ClusterScoped() {
		return list
	}
	out := make([]domainfleet.EnrollmentToken, 0, len(list))
	for _, tok := range list {
		if id.AllowsCluster(tok.Cluster) {
			out = append(out, tok)
		}
	}
	return out
}

func (s *server) verifyTokenRevokeScope(w http.ResponseWriter, r *http.Request, tokenID int64) bool {
	caller, ok := domainauth.FromContext(r.Context())
	if !ok || !caller.ClusterScoped() {
		return true
	}
	tokens, err := s.fleetPQ.ListEnrollmentTokens(r.Context())
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return false
	}
	for _, tok := range tokens {
		if tok.ID == tokenID {
			if caller.AllowsCluster(tok.Cluster) {
				return true
			}
			writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope forbids revoking enrollment token for cluster "+tok.Cluster)
			return false
		}
	}
	writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope cannot verify or revoke this enrollment token")
	return false
}

func (s *server) requireGlobalScope(w http.ResponseWriter, r *http.Request, msg string) bool {
	if id, ok := domainauth.FromContext(r.Context()); ok && id.ClusterScoped() {
		writeEnterpriseErr(w, http.StatusForbidden, msg)
		return false
	}
	return true
}

func (s *server) requireGlobalCtx(ctx context.Context, msg string) error {
	if id, ok := domainauth.FromContext(ctx); ok && id.ClusterScoped() {
		return fmt.Errorf("%w: %s", errs.ErrSealRequired, msg)
	}
	return nil
}

// requireScopedNode validates an optional ?node= query parameter and enforces
// tenant cluster isolation. Cluster-scoped callers MUST provide an allowed node ID;
// global callers may omit ?node= to target the local hub.
func (s *server) requireScopedNode(w http.ResponseWriter, r *http.Request, resource string) (string, bool) {
	nodeID := strings.TrimSpace(r.URL.Query().Get("node"))
	if nodeID != "" {
		if err := domainfleet.ValidateNodeID(domainfleet.NodeID(nodeID)); err != nil {
			writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
			return "", false
		}
		if err := s.checkNodeAccess(r.Context(), domainfleet.NodeID(nodeID)); err != nil {
			s.writeClusterScopeErr(w, err)
			return "", false
		}
		return nodeID, true
	}
	if !s.requireGlobalScope(w, r, "tenant cluster scope requires specifying an allowed ?node=<id> for "+resource) {
		return "", false
	}
	return "", true
}

func (s *server) writeClusterScopeErr(w http.ResponseWriter, err error) {
	if strings.Contains(err.Error(), "tenant cluster scope") {
		writeEnterpriseErr(w, http.StatusForbidden, err.Error())
		return
	}
	writeEnterpriseErr(w, http.StatusNotFound, err.Error())
}

func (s *server) recordFleetAudit(ctx context.Context, op string, act audit.Action, subject, detail, reason string) {
	if s.fleetAudit == nil {
		return
	}
	now := time.Now().UTC()
	if strings.TrimSpace(op) == "" {
		op = "operator"
	}
	if strings.TrimSpace(reason) == "" {
		reason = detail
	}
	if sl, err := audit.NewSeal(audit.Operator(op), now, audit.Approved, reason, ""); err == nil {
		s.fleetAudit(ctx, audit.Sealed(sl, act, subject, detail))
		return
	}
	s.fleetAudit(ctx, audit.ByOmetsuke(now, act, subject, detail, reason))
}

func (s *server) sshAllowed(r *http.Request) bool {
	if id, ok := domainauth.FromContext(r.Context()); ok && id.ClusterScoped() {
		return false
	}
	if s.allowSSHDeploy {
		return true
	}
	return s.auth == nil && loopbackHost(r.Host)
}
