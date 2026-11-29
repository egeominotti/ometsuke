package auth

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOIDCLoginAndCallback(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const issuer = "https://idp.acme.io"
	var lastNonce string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(oidcMetadata{
				Issuer:        issuer,
				AuthEndpoint:  issuer + "/authorize",
				TokenEndpoint: issuer + "/token",
				JWKSURI:       issuer + "/jwks",
			})
		case "/jwks":
			eBytes := big.NewInt(int64(priv.PublicKey.E)).Bytes()
			_ = json.NewEncoder(w).Encode(jwkSet{Keys: []jwk{{
				Kty: "RSA",
				Kid: "k1",
				Alg: "RS256",
				N:   base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes()),
				E:   base64.RawURLEncoding.EncodeToString(eBytes),
			}}})
		case "/token":
			token := signTestRS256(t, priv, "k1", map[string]any{
				"iss":    issuer,
				"aud":    "ometsuke-web",
				"sub":    "user-42",
				"name":   "Alice",
				"email":  "alice@acme.io",
				"nonce":  lastNonce,
				"groups": []string{"secops"},
				"exp":    time.Now().Add(time.Hour).Unix(),
			})
			_ = json.NewEncoder(w).Encode(map[string]string{"id_token": token})
		default:
			http.NotFound(w, r)
		}
	})
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec.Result(), nil
	})}

	oidc, err := NewOIDC(OIDCConfig{
		Issuer:         issuer,
		ClientID:       "ometsuke-web",
		RedirectURL:    "https://console.acme.io/auth/callback",
		RoleClaim:      "groups",
		AdminGroups:    []string{"sec-admins"},
		OperatorGroups: []string{"secops"},
		DefaultRole:    domainauth.RoleViewer,
		HTTPClient:     client,
	})
	if err != nil {
		t.Fatal(err)
	}
	authn, err := NewAuthenticator(Config{OIDC: oidc})
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	authn.HandleLogin(rec, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("login status = %d, want 302", rec.Code)
	}
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := loc.Query().Get("state")
	lastNonce = loc.Query().Get("nonce")
	if state == "" || lastNonce == "" || loc.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("unexpected authorize URL: %s", loc)
	}

	cbReq := httptest.NewRequest(http.MethodGet, "/auth/callback?code=abc&state="+state, nil)
	for _, c := range rec.Result().Cookies() {
		cbReq.AddCookie(c)
	}
	cbRec := httptest.NewRecorder()
	authn.HandleCallback(cbRec, cbReq)
	if cbRec.Code != http.StatusFound {
		t.Fatalf("callback status = %d, want 302: %s", cbRec.Code, cbRec.Body.String())
	}

	apiReq := httptest.NewRequest(http.MethodGet, "/api/v1/entries", nil)
	for _, c := range cbRec.Result().Cookies() {
		apiReq.AddCookie(c)
	}
	id, ok := authn.Authenticate(apiReq)
	if !ok {
		t.Fatal("expected session cookie to authenticate")
	}
	if id.Email != "alice@acme.io" || id.Role != domainauth.RoleOperator {
		t.Fatalf("unexpected identity: %+v", id)
	}

	// Tampered cookie must be refused.
	tampered := httptest.NewRequest(http.MethodGet, "/api/v1/entries", nil)
	tampered.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "tampered.sig"})
	if _, ok := authn.Authenticate(tampered); ok {
		t.Fatal("tampered cookie must not authenticate")
	}
}

func TestStaticBearerToken(t *testing.T) {
	authn, err := NewAuthenticator(Config{
		Tokens: []StaticToken{{
			Token: "tok-secret-1",
			Identity: domainauth.Identity{
				Subject: "ci-bot",
				Name:    "CI Reader",
				Role:    domainauth.RoleViewer,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/entries", nil)
	req.Header.Set("Authorization", "Bearer tok-secret-1")
	id, ok := authn.Authenticate(req)
	if !ok || id.Subject != "ci-bot" || id.Role != domainauth.RoleViewer {
		t.Fatalf("unexpected static token auth: ok=%v id=%+v", ok, id)
	}
	bad := httptest.NewRequest(http.MethodGet, "/api/v1/entries", nil)
	bad.Header.Set("Authorization", "Bearer wrong")
	if _, ok := authn.Authenticate(bad); ok {
		t.Fatal("wrong token must fail")
	}
}

func signTestRS256(t *testing.T, priv *rsa.PrivateKey, kid string, claims map[string]any) string {
	t.Helper()
	hdrBytes, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": kid, "typ": "JWT"})
	claimsBytes, _ := json.Marshal(claims)
	input := base64.RawURLEncoding.EncodeToString(hdrBytes) + "." + base64.RawURLEncoding.EncodeToString(claimsBytes)
	sum := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}
