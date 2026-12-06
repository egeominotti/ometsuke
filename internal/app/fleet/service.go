// Package fleet coordinates multi-host node registration, event ingestion and policy sync.
package fleet

import (
	"context"
	"fmt"
	"time"

	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Store persists managed fleet nodes and desired policy assignments.
type Store interface {
	UpsertNode(ctx context.Context, node domainfleet.Node) error
	ListNodes(ctx context.Context) ([]domainfleet.Node, error)
	GetNode(ctx context.Context, id domainfleet.NodeID) (domainfleet.Node, error)
	PutDesiredPolicy(ctx context.Context, p domainfleet.DesiredPolicy) error
	ListDesiredPolicies(ctx context.Context, nodeID domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error)
}

// EntrySink accepts batched entries and optional container metadata forwarded by remote node agents.
type EntrySink interface {
	RecordBatch(ctx context.Context, entries []ledger.Entry) error
}

// ContainerSink optionally persists remote container metadata alongside ingested entries.
type ContainerSink interface {
	RecordContainers(ctx context.Context, nodeID string, containers []domainfleet.ContainerMeta) error
}

// PageStore optionally supports server-side paginated/filtered fleet node queries.
type PageStore interface {
	QueryNodesPage(ctx context.Context, q domainfleet.NodeQuery, now time.Time) (domainfleet.NodePage, error)
}

// Service manages the multi-host hub state.
type Service struct {
	store Store
	sink  EntrySink
	now   func() time.Time
}

// New creates a fleet hub Service.
func New(store Store, sink EntrySink, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{store: store, sink: sink, now: now}
}

// RecordHeartbeat updates a node's health and metadata.
func (s *Service) RecordHeartbeat(ctx context.Context, hb domainfleet.Heartbeat) (domainfleet.Node, error) {
	if err := hb.Check(); err != nil {
		return domainfleet.Node{}, err
	}
	now := s.now().UTC()
	node := domainfleet.Node{
		ID:              hb.NodeID,
		Hostname:        hb.Hostname,
		Cluster:         hb.Cluster,
		Labels:          hb.Labels,
		TetragonVersion: hb.TetragonVersion,
		KernelVersion:   hb.KernelVersion,
		Capabilities:    hb.Capabilities,
		LossCount:       hb.LossCount,
		LastSeen:        now,
		Status:          domainfleet.ComputeStatus(now, now, hb.LossCount),
	}
	if err := s.store.UpsertNode(ctx, node); err != nil {
		return domainfleet.Node{}, err
	}
	return node, nil
}

// ListNodes returns all known nodes with fresh online/degraded/offline status.
func (s *Service) ListNodes(ctx context.Context) ([]domainfleet.Node, error) {
	nodes, err := s.store.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	for i := range nodes {
		nodes[i].Status = domainfleet.ComputeStatus(nodes[i].LastSeen, now, nodes[i].LossCount)
	}
	return nodes, nil
}

// GetNode returns one node with fresh status.
func (s *Service) GetNode(ctx context.Context, id domainfleet.NodeID) (domainfleet.Node, error) {
	if err := domainfleet.ValidateNodeID(id); err != nil {
		return domainfleet.Node{}, err
	}
	node, err := s.store.GetNode(ctx, id)
	if err != nil {
		return domainfleet.Node{}, err
	}
	node.Status = domainfleet.ComputeStatus(node.LastSeen, s.now().UTC(), node.LossCount)
	return node, nil
}

// Ingest validates and stores a batch of entries forwarded by a node agent.
func (s *Service) Ingest(ctx context.Context, batch domainfleet.IngestBatch) (int, error) {
	if err := domainfleet.ValidateNodeID(batch.NodeID); err != nil {
		return 0, err
	}
	if len(batch.Entries) == 0 {
		return 0, nil
	}
	if s.sink == nil {
		return 0, fmt.Errorf("fleet ingest sink not configured")
	}
	tagged := make([]ledger.Entry, len(batch.Entries))
	for i, e := range batch.Entries {
		// Unconditionally stamp the authenticated node ID so a compromised agent
		// cannot spoof telemetry attribution for another host.
		e.Node = string(batch.NodeID)
		tagged[i] = e
	}
	if err := s.sink.RecordBatch(ctx, tagged); err != nil {
		return 0, err
	}
	if cs, ok := s.sink.(ContainerSink); ok && len(batch.Containers) > 0 {
		_ = cs.RecordContainers(ctx, string(batch.NodeID), batch.Containers)
	}
	return len(tagged), nil
}

// QueryNodesPage returns a keyset-paginated slice of nodes plus global aggregate summary.
func (s *Service) QueryNodesPage(ctx context.Context, q domainfleet.NodeQuery, tunnels map[domainfleet.NodeID]bool) (domainfleet.NodePage, error) {
	now := s.now().UTC()
	var page domainfleet.NodePage
	if ps, ok := s.store.(PageStore); ok {
		var err error
		page, err = ps.QueryNodesPage(ctx, q, now)
		if err != nil {
			return domainfleet.NodePage{}, err
		}
	} else {
		list, err := s.ListNodes(ctx)
		if err != nil {
			return domainfleet.NodePage{}, err
		}
		if len(q.AllowedClusters) > 0 {
			allowed := make(map[string]bool, len(q.AllowedClusters))
			for _, c := range q.AllowedClusters {
				allowed[c] = true
			}
			filtered := make([]domainfleet.Node, 0, len(list))
			for _, n := range list {
				if allowed[n.Cluster] {
					filtered = append(filtered, n)
				}
			}
			list = filtered
		}
		page.Nodes = list
		page.Summary.Total = len(list)
	}
	for i := range page.Nodes {
		if tunnels[page.Nodes[i].ID] {
			page.Nodes[i].TunnelLive = true
		}
	}
	if len(q.AllowedClusters) > 0 {
		allowed := make(map[string]bool, len(q.AllowedClusters))
		for _, c := range q.AllowedClusters {
			allowed[c] = true
		}
		clusterLive := 0
		for id := range tunnels {
			if n, err := s.store.GetNode(ctx, id); err == nil && allowed[n.Cluster] {
				clusterLive++
			}
		}
		page.Summary.TunnelLive = clusterLive
	} else {
		page.Summary.TunnelLive = len(tunnels)
	}
	return page, nil
}

// AssignPolicy saves a sealed policy assignment for one node or the whole fleet.
func (s *Service) AssignPolicy(ctx context.Context, p domainfleet.DesiredPolicy) error {
	p.Updated = s.now().UTC()
	if err := p.Check(); err != nil {
		return err
	}
	return s.store.PutDesiredPolicy(ctx, p)
}

// DesiredPolicies returns the policies a node agent should reconcile locally.
func (s *Service) DesiredPolicies(ctx context.Context, nodeID domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error) {
	if err := domainfleet.ValidateNodeID(nodeID); err != nil {
		return nil, err
	}
	return s.store.ListDesiredPolicies(ctx, nodeID)
}
