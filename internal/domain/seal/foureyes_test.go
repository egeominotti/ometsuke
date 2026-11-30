package seal_test

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

func TestFourEyesBlocksSelfApprovalAndVerifiesEd25519(t *testing.T) {
	now := time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC)
	req, err := seal.NewApproval(now, seal.CreateRequest{
		Kind:        "policy-enforce",
		Subject:     "ometsuke-ai-agent-credential-read",
		NodeID:      "ai-gpu-01",
		Payload:     `{"mode":"enforce"}`,
		Reason:      "verified monitor telemetry on staging",
		RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatalf("NewApproval: %v", err)
	}

	// Self-approval MUST fail.
	if _, err := req.Cosign(now.Add(time.Minute), seal.CosignRequest{
		CosignedBy: "ALICE@acme.io",
		Reason:     "attempting self-approval",
	}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("self-approval err = %v, want ErrInvalid", err)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	challenge, _ := hex.DecodeString(req.ChallengeHex)
	sig := ed25519.Sign(priv, challenge)

	// Tampered signature MUST fail.
	badSig := append([]byte(nil), sig...)
	badSig[0] ^= 0xff
	if _, err := req.Cosign(now.Add(time.Minute), seal.CosignRequest{
		CosignedBy:   "bob@acme.io",
		Reason:       "cosign",
		SignatureAlg: "ed25519",
		PublicKeyHex: hex.EncodeToString(pub),
		SignatureHex: hex.EncodeToString(badSig),
	}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("tampered sig err = %v, want ErrInvalid", err)
	}

	// Valid distinct operator + valid Ed25519 signature MUST succeed.
	sealed, err := req.Cosign(now.Add(2*time.Minute), seal.CosignRequest{
		CosignedBy:   "bob@acme.io",
		Reason:       "independent review passed",
		SignatureAlg: "ed25519",
		PublicKeyHex: hex.EncodeToString(pub),
		SignatureHex: hex.EncodeToString(sig),
	})
	if err != nil {
		t.Fatalf("Cosign: %v", err)
	}
	if sealed.Status != seal.StatusSealed || !sealed.VerifiedCrypto {
		t.Fatalf("unexpected sealed state: %+v", sealed)
	}
}

func TestFourEyesVerifiesWebAuthnP256Signature(t *testing.T) {
	now := time.Now().UTC()
	req, err := seal.NewApproval(now, seal.CreateRequest{
		Kind:        "action-execute",
		Subject:     "freeze-process:4201",
		Reason:      "suspicious memfd payload",
		RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatal(err)
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	challenge, _ := hex.DecodeString(req.ChallengeHex)
	digest := sha256.Sum256(challenge)
	sig, err := ecdsa.SignASN1(rand.Reader, priv, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := req.Cosign(now.Add(time.Minute), seal.CosignRequest{
		CosignedBy:   "carol@acme.io",
		Reason:       "hardware passkey verified",
		SignatureAlg: "ecdsa-p256-sha256",
		PublicKeyHex: hex.EncodeToString(pubDER),
		SignatureHex: hex.EncodeToString(sig),
	})
	if err != nil || !sealed.VerifiedCrypto {
		t.Fatalf("P-256 cosign failed: sealed=%+v err=%v", sealed, err)
	}
}

func TestFourEyesRejectsNonP256CurveExpiredRejectAndNodeMismatch(t *testing.T) {
	now := time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC)
	req, err := seal.NewApproval(now, seal.CreateRequest{
		Kind:        "policy-enforce",
		Subject:     "cred-guard",
		NodeID:      "ai-gpu-01",
		Reason:      "node-scoped enforce",
		RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatalf("NewApproval: %v", err)
	}

	// M2: Non-P-256 ECDSA curves (e.g. P-384) MUST be rejected under ecdsa-p256-sha256.
	priv384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub384DER, err := x509.MarshalPKIXPublicKey(&priv384.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	challenge, _ := hex.DecodeString(req.ChallengeHex)
	digest := sha256.Sum256(challenge)
	sig384, err := ecdsa.SignASN1(rand.Reader, priv384, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := req.Cosign(now.Add(time.Minute), seal.CosignRequest{
		CosignedBy:   "bob@acme.io",
		Reason:       "wrong curve",
		SignatureAlg: "ecdsa-p256-sha256",
		PublicKeyHex: hex.EncodeToString(pub384DER),
		SignatureHex: hex.EncodeToString(sig384),
	}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("P-384 cosign err = %v, want ErrInvalid", err)
	}

	// L1: Rejecting an expired pending approval MUST fail.
	if _, err := req.Reject(req.ExpiresAt.Add(time.Second), "carol@acme.io", "too late"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("expired reject err = %v, want ErrInvalid", err)
	}

	// H2: ValidateForExecution MUST enforce exact NodeID binding.
	sealed, err := req.Cosign(now.Add(time.Minute), seal.CosignRequest{
		CosignedBy: "bob@acme.io",
		Reason:     "verified node scope",
	})
	if err != nil {
		t.Fatalf("Cosign: %v", err)
	}
	if err := sealed.ValidateForExecution(now.Add(2*time.Minute), "policy-enforce", "cred-guard", ""); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("node-scoped seal accepted on local hub: err = %v, want ErrInvalid", err)
	}
	if err := sealed.ValidateForExecution(now.Add(2*time.Minute), "policy-enforce", "cred-guard", "other-node"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("node-scoped seal accepted on wrong node: err = %v, want ErrInvalid", err)
	}
	if err := sealed.ValidateForExecution(now.Add(2*time.Minute), "policy-enforce", "cred-guard", "ai-gpu-01"); err != nil {
		t.Fatalf("matching node scope rejected: %v", err)
	}
}

func TestFourEyesMatchesPayloadPreventsSubstitution(t *testing.T) {
	now := time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC)
	pinned, err := seal.NewApproval(now, seal.CreateRequest{
		Kind:        "policy-enforce",
		Subject:     "cred-guard",
		NodeID:      "eu-node-01",
		Payload:     "apiVersion: cilium.io/v1alpha1\nmode: monitor\n",
		Reason:      "reviewed exact YAML",
		RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !pinned.MatchesPayload("apiVersion: cilium.io/v1alpha1\nmode: monitor\n") {
		t.Fatal("exact payload should match")
	}
	if pinned.MatchesPayload("apiVersion: cilium.io/v1alpha1\naction: Sigkill\n") {
		t.Fatal("substituted payload MUST be rejected")
	}
	if pinned.MatchesPayload("") {
		t.Fatal("empty payload MUST NOT match a payload-pinned approval")
	}

	unpinned, err := seal.NewApproval(now, seal.CreateRequest{
		Kind:        "policy-enforce",
		Subject:     "cred-guard",
		NodeID:      "eu-node-01",
		Reason:      "subject-only approval",
		RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !unpinned.MatchesPayload("any yaml") {
		t.Fatal("unpinned approval created with empty payload should remain compatible")
	}
}
