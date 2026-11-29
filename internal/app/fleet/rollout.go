package fleet

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

// RolloutPolicy names one validated YAML policy to stage across fleet nodes.
type RolloutPolicy struct {
	Name string `json:"name"`
	YAML string `json:"yaml"`
}

// RolloutRequest configures a monitor-only canary rollout across fleet nodes.
type RolloutRequest struct {
	Cluster       string               `json:"cluster,omitempty"`
	NodeIDs       []domainfleet.NodeID `json:"node_ids,omitempty"`
	CanaryPercent int                  `json:"canary_percent"`
	Mode          string               `json:"mode"`
	Policies      []RolloutPolicy      `json:"policies"`
	SealedBy      string               `json:"sealed_by"`
	Reason        string               `json:"reason"`
}

// RolloutNodeStatus records the staged policy assignments for one node.
type RolloutNodeStatus struct {
	NodeID           domainfleet.NodeID `json:"node_id"`
	Cluster          string             `json:"cluster,omitempty"`
	NodeStatus       domainfleet.Status `json:"node_status"`
	CanarySelected   bool               `json:"canary_selected"`
	AssignedPolicies []string           `json:"assigned_policies"`
}

// RolloutResult summarizes a completed monitor-first fleet rollout.
type RolloutResult struct {
	RolledOutAt   time.Time           `json:"rolled_out_at"`
	Cluster       string              `json:"cluster,omitempty"`
	Mode          string              `json:"mode"`
	CanaryPercent int                 `json:"canary_percent"`
	EligibleNodes int                 `json:"eligible_nodes"`
	TargetedNodes int                 `json:"targeted_nodes"`
	Assignments   int                 `json:"assignments"`
	Nodes         []RolloutNodeStatus `json:"nodes"`
}

// RolloutMonitorPolicies stages validated monitor-mode policies across matching fleet nodes
// with optional canary percentage selection. Switching to enforce across a fleet is strictly
// rejected here: every node must verify monitor-mode load and be explicitly human-sealed.
func (s *Service) RolloutMonitorPolicies(ctx context.Context, req RolloutRequest) (RolloutResult, error) {
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "monitor"
	}
	if mode != "monitor" {
		return RolloutResult{}, fmt.Errorf("%w: fleet rollout only stages monitor mode; enforce requires explicit per-policy human seal", errs.ErrSealRequired)
	}
	if len(req.Policies) == 0 {
		return RolloutResult{}, errs.Invalid("No policies specified", "Select at least one catalog policy or starter pack to roll out.")
	}
	if strings.TrimSpace(req.SealedBy) == "" || strings.TrimSpace(req.Reason) == "" {
		return RolloutResult{}, fmt.Errorf("%w: fleet rollout requires an operator name and written reason", errs.ErrSealRequired)
	}
	pct := req.CanaryPercent
	if pct <= 0 {
		pct = 100
	}
	if pct > 100 {
		return RolloutResult{}, errs.Invalid("Invalid canary_percent", "Canary percentage must be between 1 and 100.")
	}

	allNodes, err := s.ListNodes(ctx)
	if err != nil {
		return RolloutResult{}, err
	}
	explicit := make(map[domainfleet.NodeID]bool, len(req.NodeIDs))
	for _, id := range req.NodeIDs {
		explicit[id] = true
	}

	var eligible []domainfleet.Node
	for _, n := range allNodes {
		if req.Cluster != "" && n.Cluster != req.Cluster {
			continue
		}
		if len(explicit) > 0 && !explicit[n.ID] {
			continue
		}
		eligible = append(eligible, n)
	}
	slices.SortFunc(eligible, func(a, b domainfleet.Node) int {
		return strings.Compare(string(a.ID), string(b.ID))
	})

	targetCount := 0
	if len(eligible) > 0 {
		targetCount = min(max(int(math.Ceil(float64(len(eligible))*float64(pct)/100.0)), 1), len(eligible))
	}

	now := s.now().UTC()
	out := RolloutResult{
		RolledOutAt:   now,
		Cluster:       req.Cluster,
		Mode:          "monitor",
		CanaryPercent: pct,
		EligibleNodes: len(eligible),
		TargetedNodes: targetCount,
		Nodes:         make([]RolloutNodeStatus, 0, len(eligible)),
	}

	for idx, node := range eligible {
		selected := idx < targetCount
		st := RolloutNodeStatus{
			NodeID:         node.ID,
			Cluster:        node.Cluster,
			NodeStatus:     node.Status,
			CanarySelected: selected,
		}
		if selected {
			for _, p := range req.Policies {
				dp := domainfleet.DesiredPolicy{
					Name:     strings.TrimSpace(p.Name),
					NodeID:   node.ID,
					Cluster:  node.Cluster,
					YAML:     p.YAML,
					Mode:     "monitor",
					SealedBy: req.SealedBy,
					Reason:   req.Reason,
					Updated:  now,
				}
				if err := dp.Check(); err != nil {
					return RolloutResult{}, err
				}
				if err := s.store.PutDesiredPolicy(ctx, dp); err != nil {
					return RolloutResult{}, err
				}
				st.AssignedPolicies = append(st.AssignedPolicies, dp.Name)
				out.Assignments++
			}
		}
		out.Nodes = append(out.Nodes, st)
	}
	return out, nil
}
