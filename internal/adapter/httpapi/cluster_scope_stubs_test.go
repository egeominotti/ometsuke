package httpapi_test

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

type scopedAuditStore struct {
	govStubStore
	mu         sync.Mutex
	tokens     []domainfleet.EnrollmentToken
	nextTokID  int64
	fleetForen []forensics.FleetNodeForensics
	nodeSnaps  map[string][]forensics.SnapshotMeta
	snapBodies map[int64]forensics.HostSweepReport
}

func (s *scopedAuditStore) QueryNodesPage(_ context.Context, q domainfleet.NodeQuery, now time.Time) (domainfleet.NodePage, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 100
	}
	all := slices.Clone(s.nodes)
	slices.SortFunc(all, func(a, b domainfleet.Node) int {
		return strings.Compare(string(a.ID), string(b.ID))
	})
	var filtered []domainfleet.Node
	for _, n := range all {
		if q.Cluster != "" && n.Cluster != q.Cluster {
			continue
		}
		if q.Cursor != "" && string(n.ID) <= q.Cursor {
			continue
		}
		n.Status = domainfleet.ComputeStatus(n.LastSeen, now, n.LossCount)
		filtered = append(filtered, n)
	}
	nextCursor := ""
	if len(filtered) > limit {
		filtered = filtered[:limit]
		nextCursor = string(filtered[len(filtered)-1].ID)
	}
	return domainfleet.NodePage{
		Nodes:      filtered,
		NextCursor: nextCursor,
		Summary:    domainfleet.FleetSummary{Total: len(all)},
	}, nil
}

func (s *scopedAuditStore) ListFleetForensics(context.Context) ([]forensics.FleetNodeForensics, error) {
	return s.fleetForen, nil
}

func (s *scopedAuditStore) SaveDFIRSnapshotForNode(_ context.Context, _ string, _ forensics.HostSweepReport) (forensics.SnapshotMeta, error) {
	return forensics.SnapshotMeta{}, nil
}

func (s *scopedAuditStore) ListDFIRSnapshotsForNode(_ context.Context, nodeID string, _ int) ([]forensics.SnapshotMeta, error) {
	return s.nodeSnaps[nodeID], nil
}

func (s *scopedAuditStore) LatestDFIRSnapshotForNode(_ context.Context, nodeID string) (*forensics.HostSweepReport, error) {
	list := s.nodeSnaps[nodeID]
	if len(list) == 0 {
		return nil, nil
	}
	rep, ok := s.snapBodies[list[len(list)-1].ID]
	if !ok {
		return nil, nil
	}
	return &rep, nil
}

func (s *scopedAuditStore) SaveHardeningSnapshotForNode(_ context.Context, _ string, _ time.Time, _ string, _ hardening.Report) (forensics.HardeningSnapshotMeta, error) {
	return forensics.HardeningSnapshotMeta{}, nil
}

func (s *scopedAuditStore) ListHardeningSnapshotsForNode(_ context.Context, _ string, _ int) ([]forensics.HardeningSnapshotMeta, error) {
	return nil, nil
}

func (s *scopedAuditStore) LoadDFIRSnapshot(_ context.Context, id int64) (forensics.HostSweepReport, bool, error) {
	rep, ok := s.snapBodies[id]
	return rep, ok, nil
}

func (s *scopedAuditStore) CreateEnrollmentToken(_ context.Context, tok domainfleet.EnrollmentToken) (domainfleet.EnrollmentToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextTokID++
	tok.ID = s.nextTokID
	s.tokens = append(s.tokens, tok)
	return tok, nil
}

func (s *scopedAuditStore) ListEnrollmentTokens(_ context.Context) ([]domainfleet.EnrollmentToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.tokens), nil
}

func (s *scopedAuditStore) LookupActiveEnrollmentToken(_ context.Context, h string, now time.Time) (domainfleet.EnrollmentToken, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, tok := range s.tokens {
		if tok.TokenHash == h {
			return tok, tok.Active(now), nil
		}
	}
	return domainfleet.EnrollmentToken{}, false, nil
}

func (s *scopedAuditStore) RevokeEnrollmentToken(_ context.Context, id int64, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tokens {
		if s.tokens[i].ID == id && s.tokens[i].RevokedAt == nil {
			t := now
			s.tokens[i].RevokedAt = &t
			return nil
		}
	}
	return errs.ErrNotFound
}

func (s *scopedAuditStore) ConsumeEnrollmentAndStoreCred(_ context.Context, _ string, _ domainfleet.NodeCredential, n domainfleet.Node, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nodes = append(s.nodes, n)
	return nil
}

func (s *scopedAuditStore) LookupActiveCredByNode(context.Context, domainfleet.NodeID) (domainfleet.NodeCredential, bool, error) {
	return domainfleet.NodeCredential{}, false, nil
}

func (s *scopedAuditStore) LookupActiveCredByTokenHash(context.Context, string) (domainfleet.NodeCredential, bool, error) {
	return domainfleet.NodeCredential{}, false, nil
}

func (s *scopedAuditStore) UpdateNodeTLSKex(context.Context, domainfleet.NodeID, string) error {
	return nil
}

func (s *scopedAuditStore) RotateNodeCred(context.Context, domainfleet.NodeID, string, string, pqc.PublicIdentity, time.Time) error {
	return nil
}

func (s *scopedAuditStore) RevokeAndDeleteNode(context.Context, domainfleet.NodeID, time.Time) error {
	return nil
}
