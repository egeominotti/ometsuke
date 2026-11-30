package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

func TestOIDCSecurityInvariantsR2(t *testing.T) {
	priv1, _ := rsa.GenerateKey(rand.Reader, 2048)
	priv2, _ := rsa.GenerateKey(rand.Reader, 2048)
	jwkFor := func(p *rsa.PrivateKey, kid, use, alg string) jwk {
		return jwk{
			Kty: "RSA", Kid: kid, Use: use, Alg: alg,
			N: base64.RawURLEncoding.EncodeToString(p.PublicKey.N.Bytes()),
			E: base64.RawURLEncoding.EncodeToString(big.NewInt(int64(p.PublicKey.E)).Bytes()),
		}
	}

	const issuer = "https://idp.sec.io"
	activeKey := priv1
	activeKid := "k1"
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(oidcMetadata{
				Issuer: issuer, AuthEndpoint: issuer + "/auth?tenant=1",
				TokenEndpoint: issuer + "/token", JWKSURI: issuer + "/jwks",
			})
		case "/jwks":
			_ = json.NewEncoder(w).Encode(jwkSet{Keys: []jwk{
				jwkFor(activeKey, activeKid, "sig", "RS256"),
				jwkFor(priv2, "enc-key", "enc", "RS256"),
			}})
		default:
			http.NotFound(w, r)
		}
	})
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec.Result(), nil
	})}
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	oidc, err := NewOIDC(OIDCConfig{
		Issuer: issuer, ClientID: "app", RedirectURL: "https://hub.sec.io/auth/callback",
		ClusterClaim: "tenant_clusters", HTTPClient: client,
	})
	if err != nil {
		t.Fatal(err)
	}
	oidc.now = func() time.Time { return now }

	// 1. Empty or missing configured tenant cluster claim must fail closed (never escalate to global).
	tokEmpty := signTestRS256(t, priv1, "k1", map[string]any{
		"iss": issuer, "aud": "app", "sub": "u1", "exp": now.Add(time.Hour).Unix(),
		"tenant_clusters": []string{},
	})
	if _, err := oidc.VerifyIDToken(t.Context(), tokEmpty, ""); err == nil {
		t.Fatal("empty tenant_clusters must fail closed")
	}

	// 2. Multi-audience JWT without matching azp must fail.
	tokMultiAud := signTestRS256(t, priv1, "k1", map[string]any{
		"iss": issuer, "aud": []string{"app", "other"}, "sub": "u1", "exp": now.Add(time.Hour).Unix(),
		"tenant_clusters": []string{"prod"},
	})
	if _, err := oidc.VerifyIDToken(t.Context(), tokMultiAud, ""); err == nil {
		t.Fatal("multi-audience token without azp must fail")
	}

	// 3. Encryption key (use="enc") must never verify JWT signatures.
	tokEncKey := signTestRS256(t, priv2, "enc-key", map[string]any{
		"iss": issuer, "aud": "app", "sub": "u1", "exp": now.Add(time.Hour).Unix(),
		"tenant_clusters": []string{"prod"},
	})
	if _, err := oidc.VerifyIDToken(t.Context(), tokEncKey, ""); err == nil {
		t.Fatal("use=enc key must not verify JWT signatures")
	}

	// 4. Key rotation triggers rate-limited JWKS refresh and succeeds.
	activeKey, activeKid = priv2, "k2"
	now = now.Add(time.Minute)
	tokRotated := signTestRS256(t, priv2, "k2", map[string]any{
		"iss": issuer, "aud": []string{"app", "other"}, "azp": "app", "sub": "u1",
		"exp": now.Add(time.Hour).Unix(), "tenant_clusters": []string{"prod"},
	})
	id, err := oidc.VerifyIDToken(t.Context(), tokRotated, "")
	if err != nil || len(id.AllowedClusters) != 1 || id.AllowedClusters[0] != "prod" {
		t.Fatalf("rotated key verify = %+v, err=%v", id, err)
	}

	// 5. Short non-empty SessionSecret is rejected; HandleLogout requires POST.
	if _, err := NewAuthenticator(Config{
		Tokens:        []StaticToken{{Token: "t", Identity: domainauth.Identity{Subject: "s", Role: domainauth.RoleViewer}}},
		SessionSecret: []byte("too-short"),
	}); err == nil {
		t.Fatal("short non-empty SessionSecret must return error")
	}
	authn, err := NewAuthenticator(Config{
		Tokens: []StaticToken{{Token: "t", Identity: domainauth.Identity{Subject: "s", Role: domainauth.RoleViewer}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	getRec := httptest.NewRecorder()
	authn.HandleLogout(getRec, httptest.NewRequest(http.MethodGet, "/auth/logout", nil))
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET logout status = %d, want 405", getRec.Code)
	}
	postRec := httptest.NewRecorder()
	authn.HandleLogout(postRec, httptest.NewRequest(http.MethodPost, "/auth/logout", nil))
	if postRec.Code != http.StatusNoContent {
		t.Fatalf("POST logout status = %d, want 204", postRec.Code)
	}
}
