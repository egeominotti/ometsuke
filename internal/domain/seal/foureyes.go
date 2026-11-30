// Package seal implements Four-Eyes (two-person) operator approval requests with
// optional Ed25519 or WebAuthn P-256 (ECDSA) cryptographic signature verification.
package seal

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Status tracks the lifecycle of a Four-Eyes approval request.
type Status string

const (
	StatusPending  Status = "pending_second_seal"
	StatusSealed   Status = "sealed"
	StatusConsumed Status = "consumed"
	StatusRejected Status = "rejected"
	StatusExpired  Status = "expired"
)

// Approval represents one Two-Person (Four-Eyes) governance seal workflow.
type Approval struct {
	ID             string    `json:"id"`
	Kind           string    `json:"kind"`
	Subject        string    `json:"subject"`
	NodeID         string    `json:"node_id,omitempty"`
	PayloadSHA256  string    `json:"payload_sha256"`
	Reason         string    `json:"reason"`
	Status         Status    `json:"status"`
	RequestedBy    string    `json:"requested_by"`
	RequestedAt    time.Time `json:"requested_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	ChallengeHex   string    `json:"challenge_hex"`
	CosignedBy     string    `json:"cosigned_by,omitempty"`
	CosignedAt     time.Time `json:"cosigned_at,omitzero"`
	CosignReason   string    `json:"cosign_reason,omitempty"`
	SignatureAlg   string    `json:"signature_alg,omitempty"`
	PublicKeyHex   string    `json:"public_key_hex,omitempty"`
	SignatureHex   string    `json:"signature_hex,omitempty"`
	VerifiedCrypto bool      `json:"verified_crypto"`
	ConsumedBy     string    `json:"consumed_by,omitempty"`
	ConsumedAt     time.Time `json:"consumed_at,omitzero"`
}

// CreateRequest initiates a Four-Eyes approval request by the first operator.
type CreateRequest struct {
	Kind        string
	Subject     string
	NodeID      string
	Payload     string
	Reason      string
	RequestedBy string
	TTL         time.Duration
}

// CosignRequest records the second distinct operator's approval and optional hardware/key signature.
type CosignRequest struct {
	CosignedBy   string
	Reason       string
	SignatureAlg string // "", "ed25519", or "ecdsa-p256-sha256"
	PublicKeyHex string
	SignatureHex string
}

// NewApproval validates req and constructs a pending Four-Eyes approval with a bound challenge.
func NewApproval(now time.Time, req CreateRequest) (Approval, error) {
	kind := strings.TrimSpace(req.Kind)
	subject := strings.TrimSpace(req.Subject)
	actor := strings.TrimSpace(req.RequestedBy)
	reason := strings.TrimSpace(req.Reason)
	if kind == "" || subject == "" {
		return Approval{}, errs.Invalid("Invalid approval target", "Kind and subject are required for a Four-Eyes seal.")
	}
	if actor == "" || reason == "" {
		return Approval{}, fmt.Errorf("%w: Four-Eyes request requires an attributed operator and written reason", errs.ErrSealRequired)
	}
	ttl := req.TTL
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	if ttl > 24*time.Hour {
		ttl = 24 * time.Hour
	}
	nowUTC := now.UTC()
	exp := nowUTC.Add(ttl)

	var rawID [8]byte
	_, _ = rand.Read(rawID[:])
	id := "seal-" + hex.EncodeToString(rawID[:])

	payloadHex := ComputePayloadSHA256(kind, subject, req.NodeID, req.Payload)
	challenge := DeriveChallenge(id, payloadHex, exp)

	return Approval{
		ID:            id,
		Kind:          kind,
		Subject:       subject,
		NodeID:        strings.TrimSpace(req.NodeID),
		PayloadSHA256: payloadHex,
		Reason:        reason,
		Status:        StatusPending,
		RequestedBy:   actor,
		RequestedAt:   nowUTC,
		ExpiresAt:     exp,
		ChallengeHex:  challenge,
	}, nil
}

// ComputePayloadSHA256 returns the canonical SHA-256 hex digest bound to a Four-Eyes approval.
func ComputePayloadSHA256(kind, subject, nodeID, payload string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(kind) + "\x00" + strings.TrimSpace(subject) + "\x00" + strings.TrimSpace(nodeID) + "\x00" + payload))
	return hex.EncodeToString(sum[:])
}

// MatchesPayload reports whether payload matches the digest sealed when this approval was created.
// Approvals created with an empty payload do not pin a body; approvals with a non-empty payload
// require an exact SHA-256 match so callers cannot substitute YAML or arguments after cosigning.
func (a Approval) MatchesPayload(payload string) bool {
	if a.PayloadSHA256 == "" || a.PayloadSHA256 == ComputePayloadSHA256(a.Kind, a.Subject, a.NodeID, "") {
		return true
	}
	return a.PayloadSHA256 == ComputePayloadSHA256(a.Kind, a.Subject, a.NodeID, payload)
}

// DeriveChallenge produces the deterministic hex challenge signed by the cosigning operator.
func DeriveChallenge(id, payloadSHA256 string, expiresAt time.Time) string {
	msg := fmt.Sprintf("ometsuke-four-eyes-v1:%s:%s:%d", id, payloadSHA256, expiresAt.UTC().Unix())
	sum := sha256.Sum256([]byte(msg))
	return hex.EncodeToString(sum[:])
}

// Cosign validates a distinct second operator and optional Ed25519 / ECDSA P-256 signature.
func (a Approval) Cosign(now time.Time, req CosignRequest) (Approval, error) {
	nowUTC := now.UTC()
	if a.Status != StatusPending {
		return Approval{}, errs.Invalid("Approval not pending", fmt.Sprintf("Approval %s is already %s.", a.ID, a.Status))
	}
	if nowUTC.After(a.ExpiresAt) {
		return Approval{}, errs.Invalid("Approval expired", "Create a fresh Four-Eyes request before cosigning.")
	}
	cosigner := strings.TrimSpace(req.CosignedBy)
	reason := strings.TrimSpace(req.Reason)
	if cosigner == "" || reason == "" {
		return Approval{}, fmt.Errorf("%w: cosign requires a second operator name and written reason", errs.ErrSealRequired)
	}
	if strings.EqualFold(cosigner, strings.TrimSpace(a.RequestedBy)) {
		return Approval{}, errs.Invalid("Self-approval forbidden", "A Four-Eyes seal must be cosigned by a second, distinct operator.")
	}

	verifiedCrypto := false
	alg := strings.ToLower(strings.TrimSpace(req.SignatureAlg))
	pubHex := strings.TrimSpace(req.PublicKeyHex)
	sigHex := strings.TrimSpace(req.SignatureHex)
	if alg != "" || pubHex != "" || sigHex != "" {
		if err := verifyCosignSignature(alg, pubHex, sigHex, a.ChallengeHex); err != nil {
			return Approval{}, err
		}
		verifiedCrypto = true
	}

	out := a
	out.Status = StatusSealed
	out.CosignedBy = cosigner
	out.CosignedAt = nowUTC
	out.CosignReason = reason
	out.SignatureAlg = alg
	out.PublicKeyHex = pubHex
	out.SignatureHex = sigHex
	out.VerifiedCrypto = verifiedCrypto
	return out, nil
}

// Reject marks a pending Four-Eyes approval as rejected by an operator.
func (a Approval) Reject(now time.Time, actor, reason string) (Approval, error) {
	nowUTC := now.UTC()
	if a.Status != StatusPending {
		return Approval{}, errs.Invalid("Approval not pending", fmt.Sprintf("Approval %s is already %s.", a.ID, a.Status))
	}
	if nowUTC.After(a.ExpiresAt) {
		return Approval{}, errs.Invalid("Approval expired", "Expired Four-Eyes requests cannot be rejected.")
	}
	actor = strings.TrimSpace(actor)
	reason = strings.TrimSpace(reason)
	if actor == "" || reason == "" {
		return Approval{}, fmt.Errorf("%w: rejection requires an operator name and written reason", errs.ErrSealRequired)
	}
	out := a
	out.Status = StatusRejected
	out.CosignedBy = actor
	out.CosignedAt = nowUTC
	out.CosignReason = reason
	return out, nil
}

// EffectiveStatus reflects expiry when inspecting a stored approval at now.
func (a Approval) EffectiveStatus(now time.Time) Status {
	if (a.Status == StatusPending || a.Status == StatusSealed) && now.UTC().After(a.ExpiresAt) {
		return StatusExpired
	}
	return a.Status
}

// ValidateForExecution verifies that an approval is dual-sealed, unexpired, unconsumed,
// and bound to the exact requested action kind, subject, and node scope before single-use consumption.
func (a Approval) ValidateForExecution(now time.Time, kind, subject, nodeID string) error {
	if a.Status == StatusConsumed || !a.ConsumedAt.IsZero() {
		return fmt.Errorf("%w: Four-Eyes approval %s was already consumed", errs.ErrConflict, a.ID)
	}
	if a.Status != StatusSealed {
		return fmt.Errorf("%w: Four-Eyes approval %s is %s (must be sealed by a second distinct operator)", errs.ErrSealRequired, a.ID, a.EffectiveStatus(now))
	}
	if now.UTC().After(a.ExpiresAt) {
		return fmt.Errorf("%w: Four-Eyes approval %s expired at %s", errs.ErrSealRequired, a.ID, a.ExpiresAt.UTC().Format(time.RFC3339))
	}
	if strings.TrimSpace(a.RequestedBy) == "" || strings.TrimSpace(a.CosignedBy) == "" || strings.EqualFold(strings.TrimSpace(a.RequestedBy), strings.TrimSpace(a.CosignedBy)) {
		return fmt.Errorf("%w: Four-Eyes approval %s lacks two distinct operators", errs.ErrSealRequired, a.ID)
	}
	if !strings.EqualFold(strings.TrimSpace(a.Kind), strings.TrimSpace(kind)) ||
		strings.TrimSpace(a.Subject) != strings.TrimSpace(subject) ||
		strings.TrimSpace(a.NodeID) != strings.TrimSpace(nodeID) {
		return errs.Invalid("Four-Eyes approval mismatch", fmt.Sprintf("Approval %s is bound to %s/%s (node=%q), not %s/%s (node=%q).", a.ID, a.Kind, a.Subject, a.NodeID, kind, subject, nodeID))
	}
	return nil
}

func verifyCosignSignature(alg, pubHex, sigHex, challengeHex string) error {
	pubBytes, err := hex.DecodeString(pubHex)
	if err != nil || len(pubBytes) == 0 {
		return errs.Invalid("Invalid public key", "Public key must be valid hex.")
	}
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil || len(sigBytes) == 0 {
		return errs.Invalid("Invalid signature", "Signature must be valid hex.")
	}
	challengeBytes, err := hex.DecodeString(challengeHex)
	if err != nil || len(challengeBytes) == 0 {
		return errs.Invalid("Invalid challenge", "Approval challenge is malformed.")
	}

	switch alg {
	case "ed25519":
		if len(pubBytes) != ed25519.PublicKeySize || len(sigBytes) != ed25519.SignatureSize {
			return errs.Invalid("Invalid Ed25519 key or signature length", "Expected 32-byte Ed25519 public key and 64-byte signature.")
		}
		if !ed25519.Verify(ed25519.PublicKey(pubBytes), challengeBytes, sigBytes) {
			return errs.Invalid("Signature verification failed", "Ed25519 signature does not match the approval challenge.")
		}
		return nil
	case "ecdsa-p256-sha256":
		parsed, err := x509.ParsePKIXPublicKey(pubBytes)
		if err != nil {
			return errs.Invalid("Invalid ECDSA public key", "Expected DER-encoded PKIX P-256 public key.")
		}
		ecPub, ok := parsed.(*ecdsa.PublicKey)
		if !ok {
			return errs.Invalid("Invalid ECDSA public key", "Public key is not an ECDSA key.")
		}
		if ecPub.Curve != elliptic.P256() {
			return errs.Invalid("Invalid ECDSA curve", "Public key must use the P-256 (secp256r1) curve.")
		}
		digest := sha256.Sum256(challengeBytes)
		if !ecdsa.VerifyASN1(ecPub, digest[:], sigBytes) {
			return errs.Invalid("Signature verification failed", "ECDSA P-256 signature does not match the approval challenge.")
		}
		return nil
	default:
		return errs.Invalid("Unsupported signature algorithm", fmt.Sprintf("Algorithm %q must be ed25519 or ecdsa-p256-sha256.", alg))
	}
}
