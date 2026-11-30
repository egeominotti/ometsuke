package fleethttp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleethttp"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

type memFleetPQStore struct {
	mu     sync.Mutex
	nodes  map[domainfleet.NodeID]domainfleet.Node
	tokens map[string]domainfleet.EnrollmentToken
	creds  map[domainfleet.NodeID]domainfleet.NodeCredential
	nextID int64
}

func newMemFleetPQStore() *memFleetPQStore {
	return &memFleetPQStore{
		nodes:  map[domainfleet.NodeID]domainfleet.Node{},
		tokens: map[string]domainfleet.EnrollmentToken{},
		creds:  map[domainfleet.NodeID]domainfleet.NodeCredential{},
	}
}

func (m *memFleetPQStore) UpsertNode(_ context.Context, n domainfleet.Node) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nodes[n.ID] = n
	return nil
}
func (m *memFleetPQStore) ListNodes(_ context.Context) ([]domainfleet.Node, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]domainfleet.Node, 0, len(m.nodes))
	for _, n := range m.nodes {
		out = append(out, n)
	}
	return out, nil
}
func (m *memFleetPQStore) GetNode(_ context.Context, id domainfleet.NodeID) (domainfleet.Node, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := m.nodes[id]
	if !ok {
		return domainfleet.Node{}, errs.ErrNotFound
	}
	return n, nil
}
func (m *memFleetPQStore) PutDesiredPolicy(_ context.Context, _ domainfleet.DesiredPolicy) error {
	return nil
}
func (m *memFleetPQStore) ListDesiredPolicies(_ context.Context, _ domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error) {
	return nil, nil
}
func (m *memFleetPQStore) CreateEnrollmentToken(_ context.Context, tok domainfleet.EnrollmentToken) (domainfleet.EnrollmentToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	tok.ID = m.nextID
	m.tokens[tok.TokenHash] = tok
	return tok, nil
}
func (m *memFleetPQStore) ListEnrollmentTokens(_ context.Context) ([]domainfleet.EnrollmentToken, error) {
	return nil, nil
}
func (m *memFleetPQStore) LookupActiveEnrollmentToken(_ context.Context, h string, now time.Time) (domainfleet.EnrollmentToken, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tokens[h]
	return t, ok && t.Active(now), nil
}
func (m *memFleetPQStore) RevokeEnrollmentToken(_ context.Context, _ int64, _ time.Time) error {
	return nil
}
func (m *memFleetPQStore) ConsumeEnrollmentAndStoreCred(_ context.Context, h string, cred domainfleet.NodeCredential, node domainfleet.Node, now time.Time) error {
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
	m.nodes[node.ID] = node
	return nil
}
func (m *memFleetPQStore) LookupActiveCredByNode(_ context.Context, id domainfleet.NodeID) (domainfleet.NodeCredential, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.creds[id]
	return c, ok, nil
}
func (m *memFleetPQStore) LookupActiveCredByTokenHash(_ context.Context, h string) (domainfleet.NodeCredential, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.creds {
		if c.TokenHash == h {
			return c, true, nil
		}
	}
	return domainfleet.NodeCredential{}, false, nil
}
func (m *memFleetPQStore) UpdateNodeTLSKex(_ context.Context, _ domainfleet.NodeID, _ string) error {
	return nil
}
func (m *memFleetPQStore) RotateNodeCred(_ context.Context, id domainfleet.NodeID, expectedHash, h string, pub pqc.PublicIdentity, now time.Time) error {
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
func (m *memFleetPQStore) RevokeAndDeleteNode(_ context.Context, id domainfleet.NodeID, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.creds, id)
	delete(m.nodes, id)
	return nil
}

func TestPQEnrollInstallerRPCPollReplyAndRevocation(t *testing.T) {
	ctx := context.Background()
	st := newMemFleetPQStore()

	hubID, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	broker := appfleet.NewBroker(5 * time.Second)
	sec := appfleet.NewHubSecurity(hubID, st, broker, time.Now)
	svc := appfleet.New(st, nil, time.Now)
	h := fleethttp.New(svc, "", "admin")
	h.SetPostQuantum(sec, broker, "")

	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	rawTok, _, err := sec.CreateEnrollmentToken(ctx, appfleet.CreateTokenInput{
		Label: "lab", Cluster: "eu-west", MaxUses: 0, TTL: time.Hour, CreatedBy: "admin",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Self-hosted install.sh must validate token and include SHA-256 verification + setfacl.
	resp, err := http.Get(ts.URL + "/api/v1/fleet/install.sh?token=" + rawTok)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("install.sh status = %v err = %v", resp, err)
	}
	var scriptBuf bytes.Buffer
	_, _ = scriptBuf.ReadFrom(resp.Body)
	resp.Body.Close()
	script := scriptBuf.String()
	if !strings.Contains(script, "grep -i '^x-ometsuke-sha256:'") || !strings.Contains(script, "setfacl") || !strings.Contains(script, "ometsuke agent enroll") || strings.Contains(script, "IGNORECASE") {
		t.Fatalf("install.sh missing required POSIX hardening/enroll steps:\n%s", script)
	}
	badResp, _ := http.Get(ts.URL + "/api/v1/fleet/install.sh?token=omk_enr_wrong")
	if badResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad token install.sh status = %d, want 401", badResp.StatusCode)
	}
	badResp.Body.Close()

	// 2. Enroll node with PQ identity and decrypt HPKE-sealed credentials.
	agentID, _ := pqc.GenerateIdentity()
	enrollBody, _ := json.Marshal(appfleet.EnrollInput{
		EnrollmentToken: rawTok,
		NodeID:          "node-pq-1",
		Hostname:        "node-pq-1.internal",
		Public:          agentID.Public(),
		AgentVersion:    "0.1.0",
	})
	eResp, err := http.Post(ts.URL+"/api/v1/fleet/enroll", "application/json", bytes.NewReader(enrollBody))
	if err != nil || eResp.StatusCode != http.StatusCreated {
		t.Fatalf("enroll status = %v err = %v", eResp, err)
	}
	var enr appfleet.EnrollResponse
	_ = json.NewDecoder(eResp.Body).Decode(&enr)
	eResp.Body.Close()

	plain, err := pqc.OpenHPKE(agentID, []byte("ometsuke-hpke-v1:node-pq-1:enroll"), enr.SealedCredentials)
	if err != nil {
		t.Fatalf("OpenHPKE enroll: %v", err)
	}
	var creds appfleet.EnrolledCredentials
	_ = json.Unmarshal(plain, &creds)

	// Duplicate active node_id MUST return 409 Conflict.
	dupResp, _ := http.Post(ts.URL+"/api/v1/fleet/enroll", "application/json", bytes.NewReader(enrollBody))
	if dupResp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate enroll status = %d, want 409", dupResp.StatusCode)
	}
	dupResp.Body.Close()

	// 3. PQ-signed heartbeat passes.
	hbRaw, _ := json.Marshal(domainfleet.Heartbeat{NodeID: "node-pq-1", Hostname: "node-pq-1.internal", Cluster: "eu-west", SentAt: time.Now().UTC()})
	env, _ := pqc.SignEnvelope(agentID, "node-pq-1", "ometsuke-fleet-v1:agent:heartbeat", hbRaw, time.Now().UTC())
	envJSON, _ := json.Marshal(env)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/fleet/heartbeat", bytes.NewReader(envJSON))
	req.Header.Set("Authorization", "Bearer "+creds.NodeToken)
	req.Header.Set("Content-Type", "application/json")
	hbResp, err := http.DefaultClient.Do(req)
	if err != nil || hbResp.StatusCode != http.StatusOK {
		t.Fatalf("pq heartbeat status = %v err = %v", hbResp, err)
	}
	hbResp.Body.Close()

	// 4. Revoke node -> subsequent PQ-signed heartbeat MUST immediately fail with 401.
	if err := sec.RevokeNode(ctx, "node-pq-1"); err != nil {
		t.Fatalf("RevokeNode: %v", err)
	}
	env2, _ := pqc.SignEnvelope(agentID, "node-pq-1", "ometsuke-fleet-v1:agent:heartbeat", hbRaw, time.Now().UTC())
	env2JSON, _ := json.Marshal(env2)
	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/fleet/heartbeat", bytes.NewReader(env2JSON))
	req2.Header.Set("Authorization", "Bearer "+creds.NodeToken)
	req2.Header.Set("Content-Type", "application/json")
	revResp, err := http.DefaultClient.Do(req2)
	if err != nil || revResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked node heartbeat status = %v err = %v, want 401", revResp, err)
	}
	revResp.Body.Close()
}
