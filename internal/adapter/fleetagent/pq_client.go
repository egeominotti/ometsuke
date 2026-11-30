package fleetagent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

// PQClientConfig configures an enrolled Post-Quantum agent client.
type PQClientConfig struct {
	HubURL            string
	NodeID            domainfleet.NodeID
	Hostname          string
	Cluster           string
	Labels            map[string]string
	Token             string
	Identity          *pqc.Identity
	HubPub            pqc.PublicIdentity
	CredentialsPath   string
	HubCAPath         string
	InsecureAllowHTTP bool
	HTTPClient        *http.Client
	Log               *slog.Logger
}

// PQClient talks to the Ometsuke hub over TLS 1.3 Post-Quantum using composite
// ML-DSA-65 + Ed25519 SignedEnvelopes and HPKE MLKEM768X25519 end-to-end RPC encryption.
type PQClient struct {
	hubURL   string
	nodeID   domainfleet.NodeID
	hostname string
	cluster  string
	labels   map[string]string
	credPath string
	client   *http.Client
	nonces   *pqc.NonceCache
	log      *slog.Logger

	rotateMu sync.Mutex
	mu       sync.RWMutex
	token    string
	id       *pqc.Identity
	hubPub   pqc.PublicIdentity
}

// NewPQClient creates a validated Post-Quantum fleet agent client.
func NewPQClient(cfg PQClientConfig) (*PQClient, error) {
	hubURL, err := CheckHubURL(cfg.HubURL, cfg.InsecureAllowHTTP)
	if err != nil {
		return nil, err
	}
	if err := domainfleet.ValidateNodeID(cfg.NodeID); err != nil {
		return nil, err
	}
	if cfg.Identity == nil || cfg.Token == "" {
		return nil, errors.New("pq client requires identity and node token")
	}
	if err := cfg.HubPub.Check(); err != nil {
		return nil, fmt.Errorf("invalid pinned hub PQ public key: %w", err)
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc, err = BuildPQHTTPClient(cfg.HubCAPath, 35*time.Second)
		if err != nil {
			return nil, err
		}
	}
	log := cfg.Log
	if log == nil {
		log = slog.Default()
	}
	return &PQClient{
		hubURL:   hubURL,
		nodeID:   cfg.NodeID,
		hostname: cfg.Hostname,
		cluster:  cfg.Cluster,
		labels:   cfg.Labels,
		credPath: cfg.CredentialsPath,
		client:   hc,
		nonces:   pqc.NewNonceCache(2*time.Minute, 10_000),
		log:      log,
		token:    cfg.Token,
		id:       cfg.Identity,
		hubPub:   cfg.HubPub,
	}, nil
}

// SendHeartbeat sends a PQ-signed node heartbeat.
func (c *PQClient) SendHeartbeat(ctx context.Context, tetragonVer, kernelVer string, caps []string, loss uint64) error {
	hb := domainfleet.Heartbeat{
		NodeID: c.nodeID, Hostname: c.hostname, Cluster: c.cluster, Labels: c.labels,
		TetragonVersion: tetragonVer, KernelVersion: kernelVer, Capabilities: caps,
		LossCount: loss, SentAt: time.Now().UTC(),
	}
	_, status, err := c.postSigned(ctx, "/api/v1/fleet/heartbeat", "ometsuke-fleet-v1:agent:heartbeat", hb)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("pq heartbeat returned %d", status)
	}
	return nil
}

// ForwardEntries sends a PQ-signed batch of ledger entries and container metadata.
func (c *PQClient) ForwardEntries(ctx context.Context, entries []ledger.Entry, containers []domainfleet.ContainerMeta) error {
	if len(entries) == 0 {
		return nil
	}
	batch := domainfleet.IngestBatch{NodeID: c.nodeID, Entries: entries, Containers: containers}
	_, status, err := c.postSigned(ctx, "/api/v1/fleet/ingest", "ometsuke-fleet-v1:agent:ingest", batch)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("pq ingest returned %d", status)
	}
	return nil
}

// SendForensics pushes a PQ-signed DFIR & hardening posture summary.
func (c *PQClient) SendForensics(ctx context.Context, sweep forensics.HostSweepReport, hardeningScore int) error {
	payload := map[string]any{
		"node_id": string(c.nodeID), "hostname": c.hostname, "updated_at": time.Now().UTC(),
		"dfir_risk_score": sweep.RiskScore, "kernel_taint": sweep.Taint.RawMask,
		"dfir_findings": sweep.TotalFindings, "hardening_score": hardeningScore,
		"chain_sha256": sweep.ChainHashSHA256, "sweep": sweep,
	}
	_, status, err := c.postSigned(ctx, "/api/v1/fleet/forensics", "ometsuke-fleet-v1:agent:forensics", payload)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("pq forensics returned %d", status)
	}
	return nil
}

// FetchDesiredPolicies retrieves hub-signed, HPKE-sealed desired policies for this node.
func (c *PQClient) FetchDesiredPolicies(ctx context.Context) ([]domainfleet.DesiredPolicy, error) {
	body, status, err := c.postSigned(ctx, "/api/v1/fleet/policies/sync", "ometsuke-fleet-v1:agent:policies-sync", map[string]string{"node_id": string(c.nodeID)})
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("pq policies/sync returned %d", status)
	}
	req, err := c.verifyAndOpenHubRPC(body)
	if err != nil {
		return nil, err
	}
	if req.Method != "policies_sync" {
		return nil, fmt.Errorf("unexpected hub method %q on policies/sync", req.Method)
	}
	var out struct {
		Policies []domainfleet.DesiredPolicy `json:"policies"`
	}
	if err := json.Unmarshal(req.Params, &out); err != nil {
		return nil, err
	}
	return out.Policies, nil
}

// PollRPC long-polls the hub for one hub-signed, HPKE-encrypted RPCRequest.
// Returns (nil, nil) on clean 204 idle timeout.
func (c *PQClient) PollRPC(ctx context.Context) (*domainfleet.RPCRequest, error) {
	body, status, err := c.postSigned(ctx, "/api/v1/fleet/rpc/poll", "ometsuke-fleet-v1:agent:rpc-poll", map[string]string{"node_id": string(c.nodeID)})
	if err != nil {
		return nil, err
	}
	if status == http.StatusNoContent {
		return nil, nil
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("rpc poll returned %d", status)
	}
	req, err := c.verifyAndOpenHubRPC(body)
	if err != nil {
		return nil, err
	}
	if req.Method == "policies_sync" {
		return nil, errors.New("unexpected policies_sync envelope on rpc/poll")
	}
	return req, nil
}

// SendRPCReply HPKE-encrypts reply.Payload to the pinned hub public key and signs the reply.
func (c *PQClient) SendRPCReply(ctx context.Context, reply domainfleet.RPCReply) error {
	c.mu.RLock()
	hubPub := c.hubPub
	c.mu.RUnlock()
	reply.NodeID = c.nodeID
	if len(reply.Payload) > 0 {
		info := []byte("ometsuke-hpke-v1:" + string(c.nodeID) + ":rpc-reply:" + reply.RequestID)
		sealed, err := pqc.SealHPKE(hubPub.HPKE, info, reply.Payload)
		if err != nil {
			return err
		}
		reply.SealedBody = sealed
		reply.Payload = nil
	}
	_, status, err := c.postSigned(ctx, "/api/v1/fleet/rpc/reply", "ometsuke-fleet-v1:agent:rpc-reply", reply)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("rpc reply returned %d", status)
	}
	return nil
}

func (c *PQClient) verifyAndOpenHubRPC(body []byte) (*domainfleet.RPCRequest, error) {
	c.mu.RLock()
	hubPub, id := c.hubPub, c.id
	c.mu.RUnlock()
	var env pqc.SignedEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	if env.NodeID != string(c.nodeID) {
		return nil, errors.New("hub rpc envelope targeted a different node")
	}
	if err := pqc.VerifyEnvelope(hubPub, "ometsuke-fleet-v1:hub:rpc-req", env, time.Now().UTC(), c.nonces); err != nil {
		return nil, fmt.Errorf("hub PQ signature verification failed: %w", err)
	}
	var req domainfleet.RPCRequest
	if err := json.Unmarshal(env.Payload, &req); err != nil {
		return nil, err
	}
	if req.NodeID != c.nodeID {
		return nil, errors.New("rpc request node_id mismatch")
	}
	if !req.ExpiresAt.IsZero() && time.Now().UTC().After(req.ExpiresAt) {
		return nil, errors.New("rpc request expired")
	}
	if req.SealedBody != "" {
		info := []byte("ometsuke-hpke-v1:" + string(c.nodeID) + ":rpc-req:" + req.ID)
		plain, err := pqc.OpenHPKE(id, info, req.SealedBody)
		if err != nil {
			return nil, fmt.Errorf("decrypt rpc params: %w", err)
		}
		req.Params = plain
		req.SealedBody = ""
	}
	return &req, nil
}

func (c *PQClient) postSigned(ctx context.Context, path, ctxLabel string, payload any) ([]byte, int, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	c.mu.RLock()
	id, tok := c.id, c.token
	c.mu.RUnlock()
	env, err := pqc.SignEnvelope(id, string(c.nodeID), ctxLabel, raw, time.Now().UTC())
	if err != nil {
		return nil, 0, err
	}
	envJSON, err := json.Marshal(env)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.hubURL+path, bytes.NewReader(envJSON))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return out, resp.StatusCode, err
}
