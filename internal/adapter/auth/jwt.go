// Package auth implements OIDC, static bearer token authentication, signed
// session cookies and RBAC enforcement for the HTTP server.
package auth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"
)

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type jwkSet struct {
	Keys []jwk `json:"keys"`
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

var errJWTSignature = errors.New("jwt signature verification failed")

func verifyJWT(token string, keys []jwk, issuer, audience, nonce string, now time.Time) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed jwt")
	}
	rawHeader, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("decode jwt header: %w", err)
	}
	var hdr jwtHeader
	if err := json.Unmarshal(rawHeader, &hdr); err != nil {
		return nil, fmt.Errorf("parse jwt header: %w", err)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("decode jwt signature: %w", err)
	}
	signingInput := []byte(parts[0] + "." + parts[1])
	if !verifyWithKeys(hdr, signingInput, sig, keys) {
		return nil, errJWTSignature
	}
	rawClaims, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode jwt claims: %w", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(rawClaims, &claims); err != nil {
		return nil, fmt.Errorf("parse jwt claims: %w", err)
	}
	if err := checkClaims(claims, issuer, audience, nonce, now); err != nil {
		return nil, err
	}
	return claims, nil
}

func verifyWithKeys(hdr jwtHeader, input, sig []byte, keys []jwk) bool {
	for _, k := range keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		if k.Alg != "" && k.Alg != hdr.Alg {
			continue
		}
		if hdr.Kid != "" && k.Kid != hdr.Kid {
			continue
		}
		if verifyOneKey(hdr.Alg, input, sig, k) {
			return true
		}
	}
	return false
}

func verifyOneKey(alg string, input, sig []byte, k jwk) bool {
	switch alg {
	case "RS256":
		if k.Kty != "RSA" {
			return false
		}
		pub, err := parseRSAKey(k)
		if err != nil {
			return false
		}
		sum := sha256.Sum256(input)
		return rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig) == nil
	case "ES256":
		if k.Kty != "EC" || k.Crv != "P-256" || len(sig) != 64 {
			return false
		}
		pub, err := parseECDSAKey(k)
		if err != nil {
			return false
		}
		sum := sha256.Sum256(input)
		r := new(big.Int).SetBytes(sig[:32])
		s := new(big.Int).SetBytes(sig[32:])
		return ecdsa.Verify(pub, sum[:], r, s)
	case "EdDSA":
		if k.Kty != "OKP" || k.Crv != "Ed25519" {
			return false
		}
		raw, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return false
		}
		return ed25519.Verify(ed25519.PublicKey(raw), input, sig)
	default:
		return false
	}
}

func parseRSAKey(k jwk) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, err
	}
	e := 0
	for _, b := range eb {
		e = e<<8 | int(b)
	}
	if e < 3 {
		return nil, errors.New("invalid rsa exponent")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}, nil
}

func parseECDSAKey(k jwk) (*ecdsa.PublicKey, error) {
	xb, err := base64.RawURLEncoding.DecodeString(k.X)
	if err != nil {
		return nil, err
	}
	yb, err := base64.RawURLEncoding.DecodeString(k.Y)
	if err != nil {
		return nil, err
	}
	return &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(xb),
		Y:     new(big.Int).SetBytes(yb),
	}, nil
}

func checkClaims(claims map[string]any, issuer, audience, nonce string, now time.Time) error {
	if iss, _ := claims["iss"].(string); strings.TrimRight(iss, "/") != strings.TrimRight(issuer, "/") {
		return errors.New("jwt issuer mismatch")
	}
	if !audienceMatches(claims, audience) {
		return errors.New("jwt audience mismatch")
	}
	exp, ok := numericClaim(claims["exp"])
	if !ok || now.Unix() >= exp {
		return errors.New("jwt expired")
	}
	if nbf, ok := numericClaim(claims["nbf"]); ok && now.Unix()+60 < nbf {
		return errors.New("jwt not yet valid")
	}
	if nonce != "" {
		if got, _ := claims["nonce"].(string); got != nonce {
			return errors.New("jwt nonce mismatch")
		}
	}
	if sub, _ := claims["sub"].(string); strings.TrimSpace(sub) == "" {
		return errors.New("jwt missing subject")
	}
	return nil
}

func audienceMatches(claims map[string]any, want string) bool {
	switch v := claims["aud"].(type) {
	case string:
		return v == want
	case []any:
		if !slices.ContainsFunc(v, func(item any) bool {
			s, ok := item.(string)
			return ok && s == want
		}) {
			return false
		}
		if len(v) > 1 {
			azp, _ := claims["azp"].(string)
			return azp == want
		}
		return true
	default:
		return false
	}
}

func numericClaim(raw any) (int64, bool) {
	f, ok := raw.(float64)
	if !ok {
		return 0, false
	}
	return int64(f), true
}
