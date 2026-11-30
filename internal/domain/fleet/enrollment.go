package fleet

import (
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

// EnrollmentToken controls time-bound single-use or unlimited (MaxUses == 0)
// agent enrollment. Only TokenHash (SHA3-256) is persisted on the hub.
type EnrollmentToken struct {
	ID        int64             `json:"id"`
	TokenHash string            `json:"-"`
	Label     string            `json:"label"`
	Cluster   string            `json:"cluster,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	MaxUses   int               `json:"max_uses"` // 0 means unlimited uses until expiry/revocation
	UsesCount int               `json:"uses_count"`
	ExpiresAt time.Time         `json:"expires_at"`
	CreatedBy string            `json:"created_by"`
	CreatedAt time.Time         `json:"created_at"`
	RevokedAt *time.Time        `json:"revoked_at,omitempty"`
}

// Active reports whether the enrollment token can accept another node at now.
func (t EnrollmentToken) Active(now time.Time) bool {
	if t.RevokedAt != nil || !now.Before(t.ExpiresAt) {
		return false
	}
	return t.MaxUses == 0 || t.UsesCount < t.MaxUses
}

// NodeCredential binds one active node_id to its SHA3-256 bearer token hash
// and its hybrid Post-Quantum public key bundle (Ed25519 + ML-DSA-65 + HPKE).
type NodeCredential struct {
	ID                 int64              `json:"id"`
	NodeID             NodeID             `json:"node_id"`
	TokenHash          string             `json:"-"`
	Public             pqc.PublicIdentity `json:"public"`
	CryptoSuite        string             `json:"crypto_suite"`
	TLSKex             string             `json:"tls_kex,omitempty"`
	AgentVersion       string             `json:"agent_version,omitempty"`
	AllowRemoteActions bool               `json:"allow_remote_actions"`
	EnrolledAt         time.Time          `json:"enrolled_at"`
	RotatedAt          *time.Time         `json:"rotated_at,omitempty"`
	RevokedAt          *time.Time         `json:"revoked_at,omitempty"`
}

// Check validates NodeCredential invariants before storage.
func (c NodeCredential) Check() error {
	if err := ValidateNodeID(c.NodeID); err != nil {
		return err
	}
	if strings.TrimSpace(c.TokenHash) == "" {
		return errs.Invalid("Missing credential hash", "Node credential requires a SHA3-256 token hash.")
	}
	if err := c.Public.Check(); err != nil {
		return errs.Invalid("Invalid Post-Quantum public identity", err.Error())
	}
	return nil
}

// NodeQuery filters and paginates unlimited fleet nodes server-side.
type NodeQuery struct {
	Q               string
	Cluster         string
	AllowedClusters []string
	Status          string // "", "online", "degraded", "offline"
	Cursor          string // last NodeID seen (lexicographic keyset pagination)
	Limit           int
}

// FleetSummary carries aggregate counts across the entire fleet regardless of pagination.
type FleetSummary struct {
	Total      int      `json:"total"`
	Online     int      `json:"online"`
	Degraded   int      `json:"degraded"`
	Offline    int      `json:"offline"`
	TunnelLive int      `json:"tunnel_live"`
	PQHybrid   int      `json:"pq_hybrid"`
	Clusters   []string `json:"clusters"`
}

// NodePage is one keyset-paginated slice of managed nodes plus global fleet totals.
type NodePage struct {
	Nodes      []Node       `json:"nodes"`
	NextCursor string       `json:"next_cursor,omitempty"`
	Summary    FleetSummary `json:"summary"`
}

// ContainerMeta carries container name/image resolved locally on a remote node agent.
type ContainerMeta struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}
