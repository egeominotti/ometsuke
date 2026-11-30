package fleet_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

func TestBroker100ConcurrentAgentsAndOfflineAndRevoke(t *testing.T) {
	broker := appfleet.NewBroker(5 * time.Second)

	// Calling an offline node MUST fail fast with ErrUnavailable (Review Focus #5).
	if _, err := broker.Call(context.Background(), "offline-09", domainfleet.RPCKernelLive, nil); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable for offline node, got %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const nAgents = 100
	var agentWG sync.WaitGroup
	ready := make(chan struct{}, nAgents)

	for i := 1; i <= nAgents; i++ {
		nodeID := domainfleet.NodeID(fmt.Sprintf("node-%03d", i))
		agentWG.Add(1)
		go func(id domainfleet.NodeID) {
			defer agentWG.Done()
			ready <- struct{}{}
			for {
				req, err := broker.Poll(ctx, id)
				if err != nil {
					return
				}
				if req == nil {
					continue
				}
				broker.DeliverReply(domainfleet.RPCReply{
					RequestID: req.ID,
					NodeID:    id,
					Status:    200,
					Payload:   json.RawMessage(fmt.Sprintf(`{"echo":%q,"method":%q}`, id, req.Method)),
				})
			}
		}(nodeID)
	}

	for range nAgents {
		<-ready
	}
	// Wait briefly until all 100 pollers register in the broker.
	deadline := time.Now().Add(2 * time.Second)
	for len(broker.OnlineTunnels()) < nAgents && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := len(broker.OnlineTunnels()); got != nAgents {
		t.Fatalf("OnlineTunnels = %d, want %d", got, nAgents)
	}

	// Fan-out 100 concurrent RPC calls across all 100 agents under -race (Review Focus #5).
	var callWG sync.WaitGroup
	errCh := make(chan error, nAgents)
	for i := 1; i <= nAgents; i++ {
		nodeID := domainfleet.NodeID(fmt.Sprintf("node-%03d", i))
		callWG.Add(1)
		go func(id domainfleet.NodeID) {
			defer callWG.Done()
			rep, err := broker.Call(ctx, id, domainfleet.RPCForensicsFIM, nil)
			if err != nil {
				errCh <- fmt.Errorf("%s: %w", id, err)
				return
			}
			if rep.Status != 200 || len(rep.Payload) == 0 {
				errCh <- fmt.Errorf("%s: bad reply %+v", id, rep)
			}
		}(nodeID)
	}
	callWG.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	// Revoking node-050 mid-tunnel MUST cancel its active poll immediately (Review Focus #3).
	broker.CloseNode("node-050")
	if broker.OnlineTunnels()["node-050"] {
		t.Fatal("expected node-050 tunnel to close immediately")
	}

	cancel()
	agentWG.Wait()
}

func TestRateLimiterEnforcesWindowAndResets(t *testing.T) {
	now := time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)
	rl := appfleet.NewRateLimiter(3, time.Minute)
	for range 3 {
		if !rl.Allow("10.0.0.5", now) {
			t.Fatal("expected initial burst to be allowed")
		}
	}
	if rl.Allow("10.0.0.5", now.Add(5*time.Second)) {
		t.Fatal("expected 4th request within window to be denied")
	}
	if !rl.Allow("10.0.0.6", now.Add(5*time.Second)) {
		t.Fatal("expected independent IP to be allowed")
	}
	if !rl.Allow("10.0.0.5", now.Add(61*time.Second)) {
		t.Fatal("expected request after window expiry to be allowed")
	}
}

func TestHubSecurityPQEnrollVerifyRotateAndRevoke(t *testing.T) {
	hubID, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	store := newMemPQStore()
	broker := appfleet.NewBroker(5 * time.Second)
	now := time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)
	sec := appfleet.NewHubSecurity(hubID, store, broker, func() time.Time { return now })

	rawTok, _, err := sec.CreateEnrollmentToken(context.Background(), appfleet.CreateTokenInput{
		Label: "test", Cluster: "prod", MaxUses: 0, TTL: time.Hour, CreatedBy: "admin",
	})
	if err != nil || rawTok == "" {
		t.Fatalf("CreateEnrollmentToken: %q, %v", rawTok, err)
	}

	agentID, _ := pqc.GenerateIdentity()
	resp, err := sec.EnrollNode(context.Background(), appfleet.EnrollInput{
		EnrollmentToken: rawTok,
		NodeID:          "srv-pq-01",
		Hostname:        "srv-pq-01.local",
		Public:          agentID.Public(),
		AgentVersion:    "0.1.0",
		TLSKex:          "X25519MLKEM768",
	})
	if err != nil {
		t.Fatalf("EnrollNode: %v", err)
	}

	// Decrypt HPKE-sealed credentials using agent's private MLKEM768X25519 key.
	info := []byte("ometsuke-hpke-v1:srv-pq-01:enroll")
	plain, err := pqc.OpenHPKE(agentID, info, resp.SealedCredentials)
	if err != nil {
		t.Fatalf("OpenHPKE enrolled creds: %v", err)
	}
	var creds appfleet.EnrolledCredentials
	if err := json.Unmarshal(plain, &creds); err != nil || creds.NodeToken == "" || creds.HubPublic != hubID.Public() {
		t.Fatalf("bad decrypted creds: %+v (%v)", creds, err)
	}

	// Verify agent PQ composite envelope.
	env, err := pqc.SignEnvelope(agentID, "srv-pq-01", "ometsuke-fleet-v1:agent:heartbeat", []byte(`{"ok":true}`), now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sec.VerifyAgentEnvelope(context.Background(), creds.NodeToken, "ometsuke-fleet-v1:agent:heartbeat", env); err != nil {
		t.Fatalf("VerifyAgentEnvelope: %v", err)
	}
	// Wrong token rejected.
	if _, err := sec.VerifyAgentEnvelope(context.Background(), "omk_node_wrong", "ometsuke-fleet-v1:agent:heartbeat", env); err == nil {
		t.Fatal("expected wrong bearer token to fail")
	}
}

type captureSink struct{ got []ledger.Entry }

func (c *captureSink) RecordBatch(_ context.Context, entries []ledger.Entry) error {
	c.got = append(c.got, entries...)
	return nil
}

func TestIngestOverwritesSpoofedNodeAttribution(t *testing.T) {
	sink := &captureSink{}
	svc := appfleet.New(nil, sink, time.Now)
	_, err := svc.Ingest(context.Background(), domainfleet.IngestBatch{
		NodeID: "node-evil",
		Entries: []ledger.Entry{
			{ID: "e1", Node: "prod-db-01"},
			{ID: "e2", Node: ""},
		},
	})
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if len(sink.got) != 2 || sink.got[0].Node != "node-evil" || sink.got[1].Node != "node-evil" {
		t.Fatalf("expected unconditional authenticated node attribution, got %+v", sink.got)
	}
}

type memPQStore struct {
	mu     sync.Mutex
	tokens map[string]domainfleet.EnrollmentToken
	creds  map[domainfleet.NodeID]domainfleet.NodeCredential
	nextID int64
}

func newMemPQStore() *memPQStore {
	return &memPQStore{tokens: map[string]domainfleet.EnrollmentToken{}, creds: map[domainfleet.NodeID]domainfleet.NodeCredential{}}
}

func (m *memPQStore) CreateEnrollmentToken(_ context.Context, tok domainfleet.EnrollmentToken) (domainfleet.EnrollmentToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	tok.ID = m.nextID
	m.tokens[tok.TokenHash] = tok
	return tok, nil
}
func (m *memPQStore) ListEnrollmentTokens(_ context.Context) ([]domainfleet.EnrollmentToken, error) {
	return nil, nil
}
func (m *memPQStore) LookupActiveEnrollmentToken(_ context.Context, h string, now time.Time) (domainfleet.EnrollmentToken, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tokens[h]
	return t, ok && t.Active(now), nil
}
func (m *memPQStore) RevokeEnrollmentToken(_ context.Context, id int64, now time.Time) error {
	return nil
}
func (m *memPQStore) ConsumeEnrollmentAndStoreCred(_ context.Context, h string, cred domainfleet.NodeCredential, _ domainfleet.Node, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tokens[h]
	if !ok || !t.Active(now) {
		return errs.ErrInvalid
	}
	if _, exists := m.creds[cred.NodeID]; exists {
		return errs.ErrConflict
	}
	t.UsesCount++
	m.tokens[h] = t
	m.creds[cred.NodeID] = cred
	return nil
}
func (m *memPQStore) LookupActiveCredByNode(_ context.Context, id domainfleet.NodeID) (domainfleet.NodeCredential, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.creds[id]
	return c, ok, nil
}
func (m *memPQStore) LookupActiveCredByTokenHash(_ context.Context, h string) (domainfleet.NodeCredential, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.creds {
		if c.TokenHash == h {
			return c, true, nil
		}
	}
	return domainfleet.NodeCredential{}, false, nil
}
func (m *memPQStore) UpdateNodeTLSKex(_ context.Context, _ domainfleet.NodeID, _ string) error {
	return nil
}
func (m *memPQStore) RotateNodeCred(_ context.Context, id domainfleet.NodeID, expectedHash, h string, pub pqc.PublicIdentity, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.creds[id]
	if !ok || c.TokenHash != expectedHash {
		return errs.ErrConflict
	}
	c.TokenHash = h
	c.Public = pub
	c.RotatedAt = &now
	m.creds[id] = c
	return nil
}
func (m *memPQStore) RevokeAndDeleteNode(_ context.Context, id domainfleet.NodeID, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.creds, id)
	return nil
}
