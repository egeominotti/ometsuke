package fleethttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type memFleetStore struct {
	nodes    map[domainfleet.NodeID]domainfleet.Node
	policies []domainfleet.DesiredPolicy
}

func (m *memFleetStore) UpsertNode(_ context.Context, n domainfleet.Node) error {
	if m.nodes == nil {
		m.nodes = make(map[domainfleet.NodeID]domainfleet.Node)
	}
	m.nodes[n.ID] = n
	return nil
}

func (m *memFleetStore) ListNodes(_ context.Context) ([]domainfleet.Node, error) {
	out := make([]domainfleet.Node, 0, len(m.nodes))
	for _, n := range m.nodes {
		out = append(out, n)
	}
	return out, nil
}

func (m *memFleetStore) GetNode(_ context.Context, id domainfleet.NodeID) (domainfleet.Node, error) {
	n, ok := m.nodes[id]
	if !ok {
		return domainfleet.Node{}, errs.ErrNotFound
	}
	return n, nil
}

func (m *memFleetStore) PutDesiredPolicy(_ context.Context, p domainfleet.DesiredPolicy) error {
	m.policies = append(m.policies, p)
	return nil
}

func (m *memFleetStore) ListDesiredPolicies(_ context.Context, nodeID domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error) {
	var out []domainfleet.DesiredPolicy
	for _, p := range m.policies {
		if p.NodeID == "" || p.NodeID == nodeID {
			out = append(out, p)
		}
	}
	return out, nil
}

type memSink struct {
	entries []ledger.Entry
}

func (m *memSink) RecordBatch(_ context.Context, entries []ledger.Entry) error {
	m.entries = append(m.entries, entries...)
	return nil
}

func TestFleetHubEndpoints(t *testing.T) {
	store := &memFleetStore{}
	sink := &memSink{}
	svc := appfleet.New(store, sink, time.Now)
	h := New(svc, "node-secret-1", "alice")

	// Unauthorized heartbeat is rejected.
	unauth := httptest.NewRecorder()
	h.ServeHTTP(unauth, httptest.NewRequest(http.MethodPost, "/api/v1/fleet/heartbeat", strings.NewReader(`{}`)))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauth heartbeat = %d, want 401", unauth.Code)
	}

	// Authorized heartbeat registers node.
	hbReq := httptest.NewRequest(http.MethodPost, "/api/v1/fleet/heartbeat", strings.NewReader(`{"node_id":"worker-1","hostname":"worker-1.prod","cluster":"eu-1","tetragon_version":"v1.8.0"}`))
	hbReq.Header.Set("Authorization", "Bearer node-secret-1")
	hbRec := httptest.NewRecorder()
	h.ServeHTTP(hbRec, hbReq)
	if hbRec.Code != http.StatusOK {
		t.Fatalf("heartbeat = %d: %s", hbRec.Code, hbRec.Body.String())
	}

	// Operator lists nodes.
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/v1/nodes", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list nodes = %d", listRec.Code)
	}
	var listResp struct {
		Nodes []domainfleet.Node `json:"nodes"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil || len(listResp.Nodes) != 1 {
		t.Fatalf("unexpected nodes list: %s", listRec.Body.String())
	}

	// Operator assigns a sealed cluster-wide policy.
	polReq := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/all/policies", strings.NewReader(`{"name":"watch-shadow","yaml":"apiVersion: cilium.io/v1alpha1","mode":"monitor","reason":"baseline watch"}`))
	polRec := httptest.NewRecorder()
	h.ServeHTTP(polRec, polReq)
	if polRec.Code != http.StatusCreated {
		t.Fatalf("assign policy = %d: %s", polRec.Code, polRec.Body.String())
	}

	// Node fetches desired policies.
	fetchReq := httptest.NewRequest(http.MethodGet, "/api/v1/fleet/policies?node_id=worker-1", nil)
	fetchReq.Header.Set("Authorization", "Bearer node-secret-1")
	fetchRec := httptest.NewRecorder()
	h.ServeHTTP(fetchRec, fetchReq)
	if fetchRec.Code != http.StatusOK || !strings.Contains(fetchRec.Body.String(), "watch-shadow") {
		t.Fatalf("fetch policies = %d: %s", fetchRec.Code, fetchRec.Body.String())
	}
}
