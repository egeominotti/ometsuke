package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

func (s *server) ListNodes(ctx context.Context, _ apitypes.ListNodesRequestObject) (apitypes.ListNodesResponseObject, error) {
	if s.fleetSvc == nil {
		return nil, notBuilt()
	}
	nodes, err := s.fleetSvc.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	nodes = filterNodesByScope(ctx, nodes)
	out := make([]apitypes.FleetNode, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, wireFleetNode(n))
	}
	return apitypes.ListNodes200JSONResponse{Nodes: out}, nil
}

func (s *server) GetNode(ctx context.Context, req apitypes.GetNodeRequestObject) (apitypes.GetNodeResponseObject, error) {
	if s.fleetSvc == nil {
		return nil, notBuilt()
	}
	node, err := s.fleetSvc.GetNode(ctx, domainfleet.NodeID(req.ID))
	if err != nil {
		return nil, err
	}
	if err := s.checkClusterAccess(ctx, node.Cluster); err != nil {
		return nil, err
	}
	return apitypes.GetNode200JSONResponse(wireFleetNode(node)), nil
}

func (s *server) ListNodePolicies(ctx context.Context, req apitypes.ListNodePoliciesRequestObject) (apitypes.ListNodePoliciesResponseObject, error) {
	if s.fleetSvc == nil {
		return nil, notBuilt()
	}
	if req.ID == "all" {
		if len(domainauth.ContextAllowedClusters(ctx)) > 0 {
			return nil, s.checkClusterAccess(ctx, "*")
		}
	} else if err := s.checkNodeAccess(ctx, domainfleet.NodeID(req.ID)); err != nil {
		return nil, err
	}
	policies, err := s.fleetSvc.DesiredPolicies(ctx, domainfleet.NodeID(req.ID))
	if err != nil {
		return nil, err
	}
	out := make([]apitypes.FleetDesiredPolicy, 0, len(policies))
	for _, p := range policies {
		out = append(out, wireFleetPolicy(p))
	}
	return apitypes.ListNodePolicies200JSONResponse{Policies: out}, nil
}

func (s *server) AssignNodePolicy(ctx context.Context, req apitypes.AssignNodePolicyRequestObject) (apitypes.AssignNodePolicyResponseObject, error) {
	if s.fleetSvc == nil {
		return nil, notBuilt()
	}
	if req.ID == "all" {
		if len(domainauth.ContextAllowedClusters(ctx)) > 0 {
			return nil, s.checkClusterAccess(ctx, "*")
		}
	} else if err := s.checkNodeAccess(ctx, domainfleet.NodeID(req.ID)); err != nil {
		return nil, err
	}
	b := req.Body
	if b == nil {
		return nil, errs.Invalid(invalidTitle, "Provide the policy name, YAML, mode and reason.")
	}
	p := domainfleet.DesiredPolicy{
		Name:     b.Name,
		YAML:     b.Yaml,
		Mode:     string(b.Mode),
		Reason:   b.Reason,
		SealedBy: domainauth.OperatorName(ctx, s.operator),
	}
	if req.ID != "all" {
		p.NodeID = domainfleet.NodeID(req.ID)
	}
	if err := p.Check(); err != nil {
		return nil, err
	}
	if b.Mode == apitypes.FleetPolicyModeEnforce {
		if err := s.enforceFourEyesGateWithPayload(ctx, "policy-enforce", string(p.NodeID), []string{b.Name}, b.FourEyesApprovalID, b.Yaml); err != nil {
			return nil, err
		}
	}
	if err := s.fleetSvc.AssignPolicy(ctx, p); err != nil {
		return nil, err
	}
	// Reload or return saved projection; AssignPolicy stamps Updated inside service.
	policies, err := s.fleetSvc.DesiredPolicies(ctx, domainfleet.NodeID(req.ID))
	if err == nil {
		for _, saved := range policies {
			if saved.Name == p.Name && saved.NodeID == p.NodeID {
				return apitypes.AssignNodePolicy201JSONResponse(wireFleetPolicy(saved)), nil
			}
		}
	}
	return apitypes.AssignNodePolicy201JSONResponse(wireFleetPolicy(p)), nil
}

func wireFleetNode(n domainfleet.Node) apitypes.FleetNode {
	labels := n.Labels
	if labels == nil {
		labels = map[string]string{}
	}
	caps := n.Capabilities
	if caps == nil {
		caps = []string{}
	}
	return apitypes.FleetNode{
		ID:              string(n.ID),
		Hostname:        n.Hostname,
		Cluster:         n.Cluster,
		Labels:          labels,
		TetragonVersion: n.TetragonVersion,
		KernelVersion:   n.KernelVersion,
		Capabilities:    caps,
		LossCount:       int64(n.LossCount),
		LastSeen:        n.LastSeen,
		Status:          apitypes.FleetNodeStatus(n.Status),
	}
}

func wireFleetPolicy(p domainfleet.DesiredPolicy) apitypes.FleetDesiredPolicy {
	return apitypes.FleetDesiredPolicy{
		Name:     p.Name,
		NodeID:   string(p.NodeID),
		Yaml:     p.YAML,
		Mode:     apitypes.FleetPolicyMode(p.Mode),
		Revision: p.Revision,
		SealedBy: p.SealedBy,
		Reason:   p.Reason,
		Updated:  p.Updated,
	}
}
