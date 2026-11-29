package pqc_test

import (
	"bytes"
	"encoding/base64"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

func TestIdentityRoundTripAndPublicValidation(t *testing.T) {
	id, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity: %v", err)
	}
	seeds, err := id.Seeds()
	if err != nil {
		t.Fatalf("Seeds: %v", err)
	}
	restored, err := pqc.IdentityFromSeeds(seeds)
	if err != nil {
		t.Fatalf("IdentityFromSeeds: %v", err)
	}
	if id.Public() != restored.Public() {
		t.Fatalf("restored public identity differs:\n got: %+v\nwant: %+v", restored.Public(), id.Public())
	}
	if err := id.Public().Check(); err != nil {
		t.Fatalf("Public.Check: %v", err)
	}
	if err := (pqc.PublicIdentity{Ed25519: "bad"}).Check(); err == nil {
		t.Fatal("expected invalid public identity to fail Check")
	}
}

func TestCompositeEnvelopeSignVerifyTamperContextAndReplay(t *testing.T) {
	id, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity: %v", err)
	}
	now := time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)
	payload := []byte(`{"node_id":"srv-01","status":"online"}`)
	ctxLabel := "ometsuke-fleet-v1:agent:heartbeat"

	env, err := pqc.SignEnvelope(id, "srv-01", ctxLabel, payload, now)
	if err != nil {
		t.Fatalf("SignEnvelope: %v", err)
	}
	if env.Suite != pqc.SuiteCompositeV1 {
		t.Fatalf("suite = %q, want %q", env.Suite, pqc.SuiteCompositeV1)
	}

	nonces := pqc.NewNonceCache(2*time.Minute, 1000)
	if err := pqc.VerifyEnvelope(id.Public(), ctxLabel, env, now.Add(5*time.Second), nonces); err != nil {
		t.Fatalf("VerifyEnvelope valid failed: %v", err)
	}

	// Replay with same nonce MUST be rejected (Review Focus #1).
	if err := pqc.VerifyEnvelope(id.Public(), ctxLabel, env, now.Add(6*time.Second), nonces); err == nil {
		t.Fatal("expected replay of identical nonce to fail")
	}

	// Cross-context replay (e.g. heartbeat envelope replayed to rpc/reply) MUST fail (Review Focus #1).
	freshCache := pqc.NewNonceCache(2*time.Minute, 1000)
	if err := pqc.VerifyEnvelope(id.Public(), "ometsuke-fleet-v1:agent:rpc-reply", env, now, freshCache); err == nil {
		t.Fatal("expected cross-context ML-DSA-65/Ed25519 verification to fail")
	}

	// Clock skew beyond MaxClockSkew (30s) MUST fail.
	if err := pqc.VerifyEnvelope(id.Public(), ctxLabel, env, now.Add(pqc.MaxClockSkew+2*time.Second), pqc.NewNonceCache(2*time.Minute, 1000)); err == nil {
		t.Fatal("expected expired timestamp to fail")
	}

	// Payload tamper MUST fail.
	tampered := env
	tampered.Payload = []byte(`{"node_id":"srv-01","status":"pwned"}`)
	if err := pqc.VerifyEnvelope(id.Public(), ctxLabel, tampered, now, pqc.NewNonceCache(2*time.Minute, 1000)); err == nil {
		t.Fatal("expected tampered payload to fail")
	}

	// Flip 1 byte in Ed25519 signature -> MUST fail (AND logic).
	badEd := env
	rawEd, _ := base64.RawURLEncoding.DecodeString(env.SigEd25519)
	rawEd[0] ^= 0xff
	badEd.SigEd25519 = base64.RawURLEncoding.EncodeToString(rawEd)
	if err := pqc.VerifyEnvelope(id.Public(), ctxLabel, badEd, now, pqc.NewNonceCache(2*time.Minute, 1000)); err == nil {
		t.Fatal("expected tampered Ed25519 signature to fail")
	}

	// Flip 1 byte in ML-DSA-65 signature -> MUST fail (AND logic).
	badML := env
	rawML, _ := base64.RawURLEncoding.DecodeString(env.SigMLDSA65)
	rawML[10] ^= 0xff
	badML.SigMLDSA65 = base64.RawURLEncoding.EncodeToString(rawML)
	if err := pqc.VerifyEnvelope(id.Public(), ctxLabel, badML, now, pqc.NewNonceCache(2*time.Minute, 1000)); err == nil {
		t.Fatal("expected tampered ML-DSA-65 signature to fail")
	}
}

func TestHPKEHybridMLKEM768X25519SealOpenAndContextBinding(t *testing.T) {
	recipient, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity recipient: %v", err)
	}
	other, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity other: %v", err)
	}
	secret := []byte(`{"node_token":"omk_node_secret_256bit_value"}`)
	info := []byte("ometsuke-hpke-v1:srv-01:enroll")

	sealed, err := pqc.SealHPKE(recipient.Public().HPKE, info, secret)
	if err != nil {
		t.Fatalf("SealHPKE: %v", err)
	}
	plain, err := pqc.OpenHPKE(recipient, info, sealed)
	if err != nil {
		t.Fatalf("OpenHPKE: %v", err)
	}
	if !bytes.Equal(plain, secret) {
		t.Fatalf("plaintext mismatch: got %q want %q", plain, secret)
	}

	// Wrong recipient key MUST fail.
	if _, err := pqc.OpenHPKE(other, info, sealed); err == nil {
		t.Fatal("expected wrong recipient key to fail OpenHPKE")
	}
	// Wrong context info MUST fail.
	if _, err := pqc.OpenHPKE(recipient, []byte("ometsuke-hpke-v1:srv-02:enroll"), sealed); err == nil {
		t.Fatal("expected mismatched HPKE info context to fail")
	}
}
