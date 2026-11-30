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
	page.Nodes = filtered
	page.Summary = domainfleet.FleetSummary{Total: len(filtered)}
	clusters := make(map[string]bool)
	for _, n := range filtered {
		if n.Cluster != "" {
			clusters[n.Cluster] = true
		}
		if n.TunnelLive {
			page.Summary.TunnelLive++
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
	return page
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
	if s.allowSSHDeploy {
		return true
	}
	return s.auth == nil && loopbackHost(r.Host)
}
