package fleet_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

type memFleetStore struct {
	nodes    []domainfleet.Node
	policies []domainfleet.DesiredPolicy
}

func (m *memFleetStore) UpsertNode(_ context.Context, n domainfleet.Node) error {
	m.nodes = append(m.nodes, n)
	return nil
}
func (m *memFleetStore) ListNodes(_ context.Context) ([]domainfleet.Node, error) { return m.nodes, nil }
func (m *memFleetStore) GetNode(_ context.Context, id domainfleet.NodeID) (domainfleet.Node, error) {
	for _, n := range m.nodes {
		if n.ID == id {
			return n, nil
		}
	}
	return domainfleet.Node{}, errs.ErrNotFound
}
func (m *memFleetStore) PutDesiredPolicy(_ context.Context, p domainfleet.DesiredPolicy) error {
	m.policies = append(m.policies, p)
	return nil
}
func (m *memFleetStore) ListDesiredPolicies(_ context.Context, _ domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error) {
	return m.policies, nil
}

func TestRolloutMonitorPoliciesCanaryAndRefusesEnforce(t *testing.T) {
	now := time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC)
	st := &memFleetStore{
		nodes: []domainfleet.Node{
			{ID: "node-03", Cluster: "prod-eu", LastSeen: now},
			{ID: "node-01", Cluster: "prod-eu", LastSeen: now},
			{ID: "node-02", Cluster: "prod-eu", LastSeen: now},
			{ID: "node-04", Cluster: "staging", LastSeen: now},
		},
	}
	svc := appfleet.New(st, nil, func() time.Time { return now })

	// Must strictly reject enforce mode.
	_, err := svc.RolloutMonitorPolicies(t.Context(), appfleet.RolloutRequest{
		Cluster:       "prod-eu",
		Mode:          "enforce",
		CanaryPercent: 50,
		Policies:      []appfleet.RolloutPolicy{{Name: "ometsuke-ai-agent-credential-read", YAML: "kind: TracingPolicy"}},
		SealedBy:      "ada",
		Reason:        "should fail",
	})
	if !errors.Is(err, errs.ErrSealRequired) {
		t.Fatalf("enforce rollout err = %v, want ErrSealRequired", err)
	}

	// Canary 34% of 3 prod-eu nodes -> 2 nodes (ceil(3 * 0.34) = 2), deterministic sorted order.
	res, err := svc.RolloutMonitorPolicies(t.Context(), appfleet.RolloutRequest{
		Cluster:       "prod-eu",
		Mode:          "monitor",
		CanaryPercent: 34,
		Policies:      []appfleet.RolloutPolicy{{Name: "ometsuke-ai-agent-credential-read", YAML: "kind: TracingPolicy"}},
		SealedBy:      "ada",
		Reason:        "canary ai guard rollout",
	})
	if err != nil {
		t.Fatalf("RolloutMonitorPolicies: %v", err)
	}
	if res.EligibleNodes != 3 || res.TargetedNodes != 2 || res.Assignments != 2 {
		t.Fatalf("unexpected rollout summary: %+v", res)
	}
	if !res.Nodes[0].CanarySelected || res.Nodes[0].NodeID != "node-01" || res.Nodes[2].CanarySelected {
		t.Fatalf("unexpected canary selection: %+v", res.Nodes)
	}
}
