package fleet

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

// PQStore persists enrollment tokens and per-node Post-Quantum credentials.
type PQStore interface {
	CreateEnrollmentToken(ctx context.Context, tok domainfleet.EnrollmentToken) (domainfleet.EnrollmentToken, error)
	ListEnrollmentTokens(ctx context.Context) ([]domainfleet.EnrollmentToken, error)
	LookupActiveEnrollmentToken(ctx context.Context, tokenHash string, now time.Time) (domainfleet.EnrollmentToken, bool, error)
	RevokeEnrollmentToken(ctx context.Context, id int64, now time.Time) error
	ConsumeEnrollmentAndStoreCred(ctx context.Context, enrollTokenHash string, cred domainfleet.NodeCredential, node domainfleet.Node, now time.Time) error
	LookupActiveCredByNode(ctx context.Context, nodeID domainfleet.NodeID) (domainfleet.NodeCredential, bool, error)
	LookupActiveCredByTokenHash(ctx context.Context, tokenHash string) (domainfleet.NodeCredential, bool, error)
	UpdateNodeTLSKex(ctx context.Context, nodeID domainfleet.NodeID, tlsKex string) error
	RotateNodeCred(ctx context.Context, nodeID domainfleet.NodeID, expectedTokenHash, newTokenHash string, newPub pqc.PublicIdentity, now time.Time) error
	RevokeAndDeleteNode(ctx context.Context, nodeID domainfleet.NodeID, now time.Time) error
}

// CreateTokenInput describes a new operator-issued enrollment token.
type CreateTokenInput struct {
	Label     string
	Cluster   string
	Labels    map[string]string
	MaxUses   int // 0 = unlimited
	TTL       time.Duration
	CreatedBy string
}

// EnrollInput is submitted by `ometsuke agent enroll` to establish a node's PQ identity.
type EnrollInput struct {
	EnrollmentToken    string             `json:"enrollment_token"`
	NodeID             domainfleet.NodeID `json:"node_id"`
	Hostname           string             `json:"hostname"`
	Cluster            string             `json:"cluster,omitempty"`
	Labels             map[string]string  `json:"labels,omitempty"`
	Public             pqc.PublicIdentity `json:"public"`
	AgentVersion       string             `json:"agent_version,omitempty"`
	AllowRemoteActions bool               `json:"allow_remote_actions,omitempty"`
	TLSKex             string             `json:"-"`
}

// EnrolledCredentials is the secret payload encrypted end-to-end via HPKE MLKEM768X25519
// to the enrolling agent's public key.
type EnrolledCredentials struct {
	NodeID      domainfleet.NodeID `json:"node_id"`
	NodeToken   string             `json:"node_token"`
	Cluster     string             `json:"cluster,omitempty"`
	Labels      map[string]string  `json:"labels,omitempty"`
	HubPublic   pqc.PublicIdentity `json:"hub_public"`
	CryptoSuite string             `json:"crypto_suite"`
	HPKESuite   string             `json:"hpke_suite"`
}

// EnrollResponse carries the HPKE-sealed credentials back to the enrolling agent.
type EnrollResponse struct {
	NodeID            domainfleet.NodeID `json:"node_id"`
	CryptoSuite       string             `json:"crypto_suite"`
	HPKESuite         string             `json:"hpke_suite"`
	SealedCredentials string             `json:"sealed_credentials"`
}

// RotateInput carries an agent's new PQ public identity when rotating keys.
type RotateInput struct {
	NewPublic pqc.PublicIdentity `json:"new_public"`
}

// HubSecurity coordinates Post-Quantum enrollment, composite envelope verification,
// HPKE RPC sealing, automatic key rotation, rate limiting, and instant revocation.
type HubSecurity struct {
	hubID            *pqc.Identity
	store            PQStore
	broker           *Broker
	nonces           *pqc.NonceCache
	enrollLimiter    *RateLimiter
	ingestLimiter    *RateLimiter
	rpcLimiter       *RateLimiter
	forensicsLimiter *RateLimiter
	now              func() time.Time
}

// NewHubSecurity creates a HubSecurity controller.
func NewHubSecurity(hubID *pqc.Identity, store PQStore, broker *Broker, now func() time.Time) *HubSecurity {
	if now == nil {
		now = time.Now
	}
	return &HubSecurity{
		hubID:            hubID,
		store:            store,
		broker:           broker,
		nonces:           pqc.NewNonceCache(2*time.Minute, 200_000),
		enrollLimiter:    NewRateLimiter(15, time.Minute),
		ingestLimiter:    NewRateLimiter(300, time.Minute),
		rpcLimiter:       NewRateLimiter(600, time.Minute),
		forensicsLimiter: NewRateLimiter(12, time.Minute),
		now:              now,
	}
}

// HubIdentity returns the hub's hybrid Post-Quantum signing/encryption identity.
func (s *HubSecurity) HubIdentity() *pqc.Identity { return s.hubID }

// AllowEnrollIP checks the per-IP enrollment rate limit.
func (s *HubSecurity) AllowEnrollIP(ip string) bool { return s.enrollLimiter.Allow(ip, s.now()) }

// AllowNodeIngest checks the per-node ingest rate limit.
func (s *HubSecurity) AllowNodeIngest(nodeID domainfleet.NodeID) bool {
	return s.ingestLimiter.Allow(string(nodeID), s.now())
}

// AllowNodeRPC checks the per-node authenticated control/RPC request rate limit.
func (s *HubSecurity) AllowNodeRPC(nodeID domainfleet.NodeID) bool {
	return s.rpcLimiter.Allow(string(nodeID), s.now())
}

// AllowNodeForensics checks the per-node DFIR snapshot upload rate limit.
func (s *HubSecurity) AllowNodeForensics(nodeID domainfleet.NodeID) bool {
	return s.forensicsLimiter.Allow(string(nodeID), s.now())
}

// CreateEnrollmentToken mints a 256-bit enrollment token and stores only its SHA3-256 hash.
func (s *HubSecurity) CreateEnrollmentToken(ctx context.Context, in CreateTokenInput) (string, domainfleet.EnrollmentToken, error) {
	if in.MaxUses < 0 {
		return "", domainfleet.EnrollmentToken{}, errs.Invalid("Invalid max uses", "Max uses must be 0 (unlimited) or positive.")
	}
	if in.TTL <= 0 {
		in.TTL = 24 * time.Hour
	}
	if in.TTL > 365*24*time.Hour {
		in.TTL = 365 * 24 * time.Hour
	}
	raw, err := randomSecret("omk_enr_")
	if err != nil {
		return "", domainfleet.EnrollmentToken{}, err
	}
	now := s.now().UTC()
	tok, err := s.store.CreateEnrollmentToken(ctx, domainfleet.EnrollmentToken{
		TokenHash: pqc.SHA3Hex(raw),
		Label:     strings.TrimSpace(in.Label),
		Cluster:   strings.TrimSpace(in.Cluster),
		Labels:    in.Labels,
		MaxUses:   in.MaxUses,
		ExpiresAt: now.Add(in.TTL),
		CreatedBy: in.CreatedBy,
		CreatedAt: now,
	})
	if err != nil {
		return "", domainfleet.EnrollmentToken{}, err
	}
	return raw, tok, nil
}

// ListEnrollmentTokens returns metadata for all issued enrollment tokens.
func (s *HubSecurity) ListEnrollmentTokens(ctx context.Context) ([]domainfleet.EnrollmentToken, error) {
	return s.store.ListEnrollmentTokens(ctx)
}

// ValidateEnrollmentToken checks whether a raw enrollment token is currently active.
func (s *HubSecurity) ValidateEnrollmentToken(ctx context.Context, rawToken string) (domainfleet.EnrollmentToken, bool, error) {
	if strings.TrimSpace(rawToken) == "" {
		return domainfleet.EnrollmentToken{}, false, nil
	}
	return s.store.LookupActiveEnrollmentToken(ctx, pqc.SHA3Hex(strings.TrimSpace(rawToken)), s.now().UTC())
}

// RevokeEnrollmentToken revokes an enrollment token by ID.
func (s *HubSecurity) RevokeEnrollmentToken(ctx context.Context, id int64) error {
	return s.store.RevokeEnrollmentToken(ctx, id, s.now().UTC())
}

// EnrollNode validates the enrollment token, registers the node's PQ public keys,
// mints a per-node 256-bit bearer secret, and seals it end-to-end with HPKE MLKEM768X25519.
func (s *HubSecurity) EnrollNode(ctx context.Context, in EnrollInput) (EnrollResponse, error) {
	if err := domainfleet.ValidateNodeID(in.NodeID); err != nil {
		return EnrollResponse{}, err
	}
	if strings.TrimSpace(in.Hostname) == "" || len(in.Hostname) > 255 {
		return EnrollResponse{}, errs.Invalid("Invalid hostname", "Hostname must be 1..255 characters.")
	}
	if err := in.Public.Check(); err != nil {
		return EnrollResponse{}, errs.Invalid("Invalid Post-Quantum public identity", err.Error())
	}
	tok, ok, err := s.ValidateEnrollmentToken(ctx, in.EnrollmentToken)
	if err != nil {
		return EnrollResponse{}, err
	}
	if !ok {
		return EnrollResponse{}, errs.Invalid("Invalid enrollment token", "Token is unknown, expired, exhausted, or revoked.")
	}
	nodeToken, err := randomSecret("omk_node_")
	if err != nil {
		return EnrollResponse{}, err
	}
	now := s.now().UTC()
	cluster := strings.TrimSpace(in.Cluster)
	if tokCluster := strings.TrimSpace(tok.Cluster); tokCluster != "" {
		if cluster != "" && !strings.EqualFold(cluster, tokCluster) {
			return EnrollResponse{}, errs.Invalid("Cluster mismatch", fmt.Sprintf("Enrollment token is bound to cluster %q and cannot enroll into %q.", tokCluster, cluster))
		}
		cluster = tokCluster
	}
	labels := in.Labels
	if len(labels) == 0 {
		labels = tok.Labels
	}
	cred := domainfleet.NodeCredential{
		NodeID:             in.NodeID,
		TokenHash:          pqc.SHA3Hex(nodeToken),
		Public:             in.Public,
		CryptoSuite:        pqc.SuiteCompositeV1,
		TLSKex:             in.TLSKex,
		AgentVersion:       strings.TrimSpace(in.AgentVersion),
		AllowRemoteActions: in.AllowRemoteActions,
		EnrolledAt:         now,
	}
	node := domainfleet.Node{
		ID:       in.NodeID,
		Hostname: strings.TrimSpace(in.Hostname),
		Cluster:  cluster,
		Labels:   labels,
		LastSeen: now,
	}
	if err := s.store.ConsumeEnrollmentAndStoreCred(ctx, pqc.SHA3Hex(strings.TrimSpace(in.EnrollmentToken)), cred, node, now); err != nil {
		return EnrollResponse{}, err
	}
	if s.broker != nil {
		s.broker.AllowNode(in.NodeID)
	}
	secretJSON, err := json.Marshal(EnrolledCredentials{
		NodeID:      in.NodeID,
		NodeToken:   nodeToken,
		Cluster:     cluster,
		Labels:      labels,
		HubPublic:   s.hubID.Public(),
		CryptoSuite: pqc.SuiteCompositeV1,
		HPKESuite:   pqc.HPKESuiteV1,
	})
	if err != nil {
		return EnrollResponse{}, err
	}
	info := []byte("ometsuke-hpke-v1:" + string(in.NodeID) + ":enroll")
	sealed, err := pqc.SealHPKE(in.Public.HPKE, info, secretJSON)
	if err != nil {
		return EnrollResponse{}, fmt.Errorf("seal enrollment credentials: %w", err)
	}
	return EnrollResponse{
		NodeID:            in.NodeID,
		CryptoSuite:       pqc.SuiteCompositeV1,
		HPKESuite:         pqc.HPKESuiteV1,
		SealedCredentials: sealed,
	}, nil
}

func randomSecret(prefix string) (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(b[:]), nil
}
