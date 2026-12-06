package pqc

import (
	"crypto/ed25519"
	"crypto/hpke"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha3"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MaxClockSkew bounds accepted envelope timestamp drift for anti-replay protection.
const MaxClockSkew = 30 * time.Second

// SignedEnvelope carries a JSON payload authenticated with tightly-bound
// composite Ed25519 + ML-DSA-65 signatures and anti-replay metadata.
type SignedEnvelope struct {
	Suite      string          `json:"suite"`
	NodeID     string          `json:"node_id"`
	Timestamp  int64           `json:"timestamp"`
	Nonce      string          `json:"nonce"`
	BodySHA3   string          `json:"body_sha3"`
	SigEd25519 string          `json:"sig_ed25519"`
	SigMLDSA65 string          `json:"sig_mldsa65"`
	Payload    json.RawMessage `json:"payload"`
}

// SignEnvelope creates a tightly-bound composite Ed25519 + ML-DSA-65 SignedEnvelope.
// Both algorithms sign the exact canonical transcript including ctxLabel, and ML-DSA-65
// additionally enforces FIPS 204 domain separation via Options{Context: ctxLabel}.
func SignEnvelope(id *Identity, nodeID, ctxLabel string, payload []byte, now time.Time) (SignedEnvelope, error) {
	if id == nil || len(id.edPriv) == 0 || id.mlPriv == nil {
		return SignedEnvelope{}, errors.New("signing identity not initialized")
	}
	if len(ctxLabel) == 0 || len(ctxLabel) > 255 {
		return SignedEnvelope{}, errors.New("signature context must be 1..255 bytes")
	}
	if len(payload) == 0 {
		payload = []byte("{}")
	}
	var nonceRaw [16]byte
	if _, err := rand.Read(nonceRaw[:]); err != nil {
		return SignedEnvelope{}, fmt.Errorf("generate nonce: %w", err)
	}
	nonce := hex.EncodeToString(nonceRaw[:])
	sum := sha3.Sum256(payload)
	bodyHash := hex.EncodeToString(sum[:])
	ts := now.UTC().Unix()

	transcript := canonicalTranscript(SuiteCompositeV1, ctxLabel, nodeID, ts, nonce, bodyHash)
	sigEd := ed25519.Sign(id.edPriv, transcript)
	sigML, err := id.mlPriv.Sign(rand.Reader, transcript, &mldsa.Options{Context: ctxLabel})
	if err != nil {
		return SignedEnvelope{}, fmt.Errorf("ml-dsa-65 sign: %w", err)
	}
	return SignedEnvelope{
		Suite:      SuiteCompositeV1,
		NodeID:     nodeID,
		Timestamp:  ts,
		Nonce:      nonce,
		BodySHA3:   bodyHash,
		SigEd25519: encodeB64(sigEd),
		SigMLDSA65: encodeB64(sigML),
		Payload:    append(json.RawMessage(nil), payload...),
	}, nil
}

// VerifyEnvelope checks suite, timestamp window, nonce uniqueness, SHA3-256 body integrity,
// and BOTH Ed25519 AND ML-DSA-65 signatures (AND logic with FIPS 204 context separation).
func VerifyEnvelope(pub PublicIdentity, ctxLabel string, env SignedEnvelope, now time.Time, nonces *NonceCache) error {
	if env.Suite != SuiteCompositeV1 {
		return fmt.Errorf("unsupported crypto suite %q", env.Suite)
	}
	if len(ctxLabel) == 0 || len(ctxLabel) > 255 {
		return errors.New("invalid verification context")
	}
	if len(env.Nonce) < 16 || len(env.Nonce) > 128 {
		return errors.New("invalid envelope nonce")
	}
	skew := now.UTC().Sub(time.Unix(env.Timestamp, 0).UTC())
	if skew < -MaxClockSkew || skew > MaxClockSkew {
		return errors.New("envelope timestamp outside anti-replay window")
	}
	payload := []byte(env.Payload)
	if len(payload) == 0 {
		payload = []byte("{}")
	}
	wantSum := sha3.Sum256(payload)
	wantHash := hex.EncodeToString(wantSum[:])
	if subtle.ConstantTimeCompare([]byte(strings.ToLower(env.BodySHA3)), []byte(wantHash)) != 1 {
		return errors.New("envelope payload SHA3-256 mismatch")
	}

	edPub, err := pub.edPublicKey()
	if err != nil {
		return err
	}
	mlPub, err := pub.mlPublicKey()
	if err != nil {
		return err
	}
	sigEd, err := decodeB64(env.SigEd25519)
	if err != nil || len(sigEd) != ed25519.SignatureSize {
		return errors.New("invalid ed25519 signature encoding")
	}
	sigML, err := decodeB64(env.SigMLDSA65)
	if err != nil || len(sigML) == 0 {
		return errors.New("invalid ml-dsa-65 signature encoding")
	}

	transcript := canonicalTranscript(env.Suite, ctxLabel, env.NodeID, env.Timestamp, env.Nonce, wantHash)
	if !ed25519.Verify(edPub, transcript, sigEd) {
		return errors.New("ed25519 signature verification failed")
	}
	if err := mldsa.Verify(mlPub, transcript, sigML, &mldsa.Options{Context: ctxLabel}); err != nil {
		return fmt.Errorf("ml-dsa-65 signature verification failed: %w", err)
	}
	if nonces != nil && nonces.SeenOrAdd(env.NodeID+":"+ctxLabel+":"+env.Nonce, now) {
		return errors.New("replayed envelope nonce rejected")
	}
	return nil
}

// SealHPKE encrypts plaintext end-to-end to recipientHPKEPub using RFC 9180 HPKE
// MLKEM768-X25519 (X-Wing) + HKDF-SHA256 + AES-256-GCM bound to context info.
func SealHPKE(recipientHPKEPub string, info, plaintext []byte) (string, error) {
	pk, err := parseHPKEPublicKey(recipientHPKEPub)
	if err != nil {
		return "", err
	}
	ct, err := hpke.Seal(pk, hpke.HKDFSHA256(), hpke.AES256GCM(), info, plaintext)
	if err != nil {
		return "", fmt.Errorf("hpke seal: %w", err)
	}
	return encodeB64(ct), nil
}

// OpenHPKE decrypts a base64url HPKE MLKEM768-X25519 sealed payload bound to info.
func OpenHPKE(id *Identity, info []byte, sealedB64 string) ([]byte, error) {
	if id == nil || id.hpkePriv == nil {
		return nil, errors.New("decryption identity not initialized")
	}
	ct, err := decodeB64(sealedB64)
	if err != nil {
		return nil, errors.New("invalid hpke ciphertext encoding")
	}
	pt, err := hpke.Open(id.hpkePriv, hpke.HKDFSHA256(), hpke.AES256GCM(), info, ct)
	if err != nil {
		return nil, fmt.Errorf("hpke open: %w", err)
	}
	return pt, nil
}

// SHA3Hex returns the lowercase hex SHA3-256 digest of s (for hashing secrets at rest).
func SHA3Hex(s string) string {
	sum := sha3.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func canonicalTranscript(suite, ctxLabel, nodeID string, ts int64, nonce, bodyHash string) []byte {
	return []byte(suite + "\n" + ctxLabel + "\n" + nodeID + "\n" + strconv.FormatInt(ts, 10) + "\n" + nonce + "\n" + bodyHash)
}

// NonceCache tracks recently verified nonces within a bounded TTL window with
// per-node quotas so one flooding node cannot exhaust anti-replay capacity fleet-wide.
type NonceCache struct {
	mu         sync.Mutex
	ttl        time.Duration
	maxEntries int
	maxPerNode int
	seen       map[string]time.Time
	perNode    map[string]int
}

// NewNonceCache constructs a thread-safe bounded anti-replay nonce cache.
func NewNonceCache(ttl time.Duration, maxEntries int) *NonceCache {
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	if maxEntries <= 0 {
		maxEntries = 100_000
	}
	perNode := maxEntries
	if maxEntries >= 2000 {
		perNode = min(maxEntries/20, 5000)
	}
	return &NonceCache{
		ttl:        ttl,
		maxEntries: maxEntries,
		maxPerNode: perNode,
		seen:       make(map[string]time.Time, 256),
		perNode:    make(map[string]int, 64),
	}
}

// SeenOrAdd returns true if key was already recorded within TTL; otherwise records it.
func (c *NonceCache) SeenOrAdd(key string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if exp, ok := c.seen[key]; ok && now.Before(exp) {
		return true
	}
	node, _, _ := strings.Cut(key, ":")
	if _, existed := c.seen[key]; existed {
		delete(c.seen, key)
		c.decNode(node)
	}
	if len(c.seen) >= c.maxEntries || c.perNode[node] >= c.maxPerNode {
		for k, exp := range c.seen {
			if !now.Before(exp) {
				delete(c.seen, k)
				n, _, _ := strings.Cut(k, ":")
				c.decNode(n)
			}
		}
		if len(c.seen) >= c.maxEntries || c.perNode[node] >= c.maxPerNode {
			return true
		}
	}
	c.seen[key] = now.Add(c.ttl)
	c.perNode[node]++
	return false
}

func (c *NonceCache) decNode(node string) {
	if n := c.perNode[node]; n <= 1 {
		delete(c.perNode, node)
	} else {
		c.perNode[node] = n - 1
	}
}
