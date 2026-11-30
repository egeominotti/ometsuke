// Package pqc implements Ometsuke's Post-Quantum hybrid zero-trust cryptography
// using Go 1.27 standard library primitives: NIST FIPS 204 (ML-DSA-65) + Ed25519
// composite tightly-bound signatures and RFC 9180 HPKE MLKEM768-X25519 (X-Wing)
// + HKDF-SHA256 + AES-256-GCM end-to-end payload encryption.
package pqc

import (
	"crypto/ed25519"
	"crypto/hpke"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// SuiteCompositeV1 names the hybrid Ed25519 + ML-DSA-65 signature suite.
const SuiteCompositeV1 = "composite-ed25519-mldsa65-v1"

// HPKESuiteV1 names the hybrid ML-KEM-768 + X25519 (X-Wing) HPKE suite.
const HPKESuiteV1 = "hpke-mlkem768x25519-hkdfsha256-aes256gcm-v1"

// Identity holds a node's or hub's hybrid Post-Quantum signing and encryption keys.
// Private material stays strictly in memory or 0600 local files.
type Identity struct {
	edPriv   ed25519.PrivateKey
	edPub    ed25519.PublicKey
	mlPriv   *mldsa.PrivateKey
	mlPub    *mldsa.PublicKey
	hpkePriv hpke.PrivateKey
	hpkePub  hpke.PublicKey
}

// IdentitySeeds holds base64url-encoded private key seeds for 0600 persistence.
type IdentitySeeds struct {
	Suite   string `json:"suite"`
	Ed25519 string `json:"ed25519_seed"`
	MLDSA65 string `json:"mldsa65_seed"`
	HPKE    string `json:"hpke_mlkem768x25519_priv"`
}

// PublicIdentity carries the base64url-encoded hybrid public keys of a hub or node.
type PublicIdentity struct {
	Ed25519 string `json:"pub_ed25519"`
	MLDSA65 string `json:"pub_mldsa65"`
	HPKE    string `json:"pub_hpke"`
}

// GenerateIdentity creates a fresh hybrid Ed25519 + ML-DSA-65 + HPKE MLKEM768X25519 identity.
func GenerateIdentity() (*Identity, error) {
	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key: %w", err)
	}
	mlPriv, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return nil, fmt.Errorf("generate ml-dsa-65 key: %w", err)
	}
	hpkePriv, err := hpke.MLKEM768X25519().GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("generate hpke mlkem768x25519 key: %w", err)
	}
	return &Identity{
		edPriv:   edPriv,
		edPub:    edPub,
		mlPriv:   mlPriv,
		mlPub:    mlPriv.PublicKey(),
		hpkePriv: hpkePriv,
		hpkePub:  hpkePriv.PublicKey(),
	}, nil
}

// IdentityFromSeeds reconstructs a hybrid Identity from persisted base64url seeds.
func IdentityFromSeeds(seeds IdentitySeeds) (*Identity, error) {
	edSeed, err := decodeB64(seeds.Ed25519)
	if err != nil || len(edSeed) != ed25519.SeedSize {
		return nil, errors.New("invalid ed25519 seed")
	}
	edPriv := ed25519.NewKeyFromSeed(edSeed)
	edPub := edPriv.Public().(ed25519.PublicKey)

	mlSeed, err := decodeB64(seeds.MLDSA65)
	if err != nil {
		return nil, fmt.Errorf("decode ml-dsa-65 seed: %w", err)
	}
	mlPriv, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), mlSeed)
	if err != nil {
		return nil, fmt.Errorf("restore ml-dsa-65 key: %w", err)
	}

	hpkeBytes, err := decodeB64(seeds.HPKE)
	if err != nil {
		return nil, fmt.Errorf("decode hpke key: %w", err)
	}
	hpkePriv, err := hpke.MLKEM768X25519().NewPrivateKey(hpkeBytes)
	if err != nil {
		return nil, fmt.Errorf("restore hpke mlkem768x25519 key: %w", err)
	}

	return &Identity{
		edPriv:   edPriv,
		edPub:    edPub,
		mlPriv:   mlPriv,
		mlPub:    mlPriv.PublicKey(),
		hpkePriv: hpkePriv,
		hpkePub:  hpkePriv.PublicKey(),
	}, nil
}

// Seeds exports the private seeds of id for 0600 disk storage.
func (id *Identity) Seeds() (IdentitySeeds, error) {
	if id == nil || len(id.edPriv) == 0 || id.mlPriv == nil || id.hpkePriv == nil {
		return IdentitySeeds{}, errors.New("uninitialized pqc identity")
	}
	hpkeBytes, err := id.hpkePriv.Bytes()
	if err != nil {
		return IdentitySeeds{}, fmt.Errorf("serialize hpke key: %w", err)
	}
	return IdentitySeeds{
		Suite:   SuiteCompositeV1,
		Ed25519: encodeB64(id.edPriv.Seed()),
		MLDSA65: encodeB64(id.mlPriv.Bytes()),
		HPKE:    encodeB64(hpkeBytes),
	}, nil
}

// Public returns the shareable hybrid public key bundle for id.
func (id *Identity) Public() PublicIdentity {
	if id == nil || len(id.edPub) == 0 || id.mlPub == nil || id.hpkePub == nil {
		return PublicIdentity{}
	}
	return PublicIdentity{
		Ed25519: encodeB64(id.edPub),
		MLDSA65: encodeB64(id.mlPub.Bytes()),
		HPKE:    encodeB64(id.hpkePub.Bytes()),
	}
}

// Check verifies that all three hybrid public keys decode and instantiate cleanly.
func (p PublicIdentity) Check() error {
	if _, err := p.edPublicKey(); err != nil {
		return err
	}
	if _, err := p.mlPublicKey(); err != nil {
		return err
	}
	if _, err := parseHPKEPublicKey(p.HPKE); err != nil {
		return err
	}
	return nil
}

func (p PublicIdentity) edPublicKey() (ed25519.PublicKey, error) {
	b, err := decodeB64(p.Ed25519)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("invalid ed25519 public key")
	}
	return ed25519.PublicKey(b), nil
}

func (p PublicIdentity) mlPublicKey() (*mldsa.PublicKey, error) {
	b, err := decodeB64(p.MLDSA65)
	if err != nil {
		return nil, errors.New("invalid ml-dsa-65 public key encoding")
	}
	pk, err := mldsa.NewPublicKey(mldsa.MLDSA65(), b)
	if err != nil {
		return nil, fmt.Errorf("invalid ml-dsa-65 public key: %w", err)
	}
	return pk, nil
}

func parseHPKEPublicKey(b64 string) (hpke.PublicKey, error) {
	b, err := decodeB64(b64)
	if err != nil {
		return nil, errors.New("invalid hpke public key encoding")
	}
	pk, err := hpke.MLKEM768X25519().NewPublicKey(b)
	if err != nil {
		return nil, fmt.Errorf("invalid hpke mlkem768x25519 public key: %w", err)
	}
	return pk, nil
}

func encodeB64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func decodeB64(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimSpace(s))
}
