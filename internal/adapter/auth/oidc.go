package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

// OIDCConfig configures an OpenID Connect identity provider.
type OIDCConfig struct {
	Issuer         string
	ClientID       string
	ClientSecret   string
	RedirectURL    string
	RoleClaim      string
	AdminGroups    []string
	OperatorGroups []string
	DefaultRole    domainauth.Role
	HTTPClient     *http.Client
}

type oidcMetadata struct {
	Issuer        string `json:"issuer"`
	AuthEndpoint  string `json:"authorization_endpoint"`
	TokenEndpoint string `json:"token_endpoint"`
	JWKSURI       string `json:"jwks_uri"`
}

type pendingAuth struct {
	Verifier  string
	Nonce     string
	CreatedAt time.Time
}

// OIDC handles OpenID Connect discovery, PKCE authorization and ID token verification.
type OIDC struct {
	cfg    OIDCConfig
	client *http.Client
	now    func() time.Time

	mu        sync.Mutex
	meta      *oidcMetadata
	keys      []jwk
	keysUntil time.Time
	pending   map[string]pendingAuth
}

// NewOIDC constructs an OIDC adapter. Discovery is loaded lazily on first use.
func NewOIDC(cfg OIDCConfig) (*OIDC, error) {
	if strings.TrimSpace(cfg.Issuer) == "" || strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.RedirectURL) == "" {
		return nil, errors.New("oidc requires issuer, client_id and redirect_url")
	}
	if cfg.RoleClaim == "" {
		cfg.RoleClaim = "groups"
	}
	if !cfg.DefaultRole.Valid() {
		cfg.DefaultRole = domainauth.RoleViewer
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &OIDC{
		cfg:     cfg,
		client:  client,
		now:     time.Now,
		pending: make(map[string]pendingAuth),
	}, nil
}

// BeginLogin generates a PKCE authorization URL and CSRF state token.
func (o *OIDC) BeginLogin(ctx context.Context) (authURL, state string, err error) {
	meta, err := o.discover(ctx)
	if err != nil {
		return "", "", err
	}
	state = randomURLToken(24)
	verifier := randomURLToken(32)
	nonce := randomURLToken(24)
	challengeSum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeSum[:])

	o.mu.Lock()
	o.prunePendingLocked()
	o.pending[state] = pendingAuth{Verifier: verifier, Nonce: nonce, CreatedAt: o.now()}
	o.mu.Unlock()

	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", o.cfg.ClientID)
	q.Set("redirect_uri", o.cfg.RedirectURL)
	q.Set("scope", "openid profile email")
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	return meta.AuthEndpoint + "?" + q.Encode(), state, nil
}

// Exchange exchanges an authorization code and verifies the returned ID token.
func (o *OIDC) Exchange(ctx context.Context, code, state string) (domainauth.Identity, error) {
	o.mu.Lock()
	p, ok := o.pending[state]
	if ok {
		delete(o.pending, state)
	}
	o.mu.Unlock()
	if !ok || o.now().Sub(p.CreatedAt) > 10*time.Minute {
		return domainauth.Identity{}, errors.New("invalid or expired login state")
	}
	meta, err := o.discover(ctx)
	if err != nil {
		return domainauth.Identity{}, err
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", o.cfg.RedirectURL)
	form.Set("client_id", o.cfg.ClientID)
	form.Set("code_verifier", p.Verifier)
	if o.cfg.ClientSecret != "" {
		form.Set("client_secret", o.cfg.ClientSecret)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, meta.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return domainauth.Identity{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := o.client.Do(req)
	if err != nil {
		return domainauth.Identity{}, fmt.Errorf("oidc token exchange: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || resp.StatusCode != http.StatusOK {
		return domainauth.Identity{}, fmt.Errorf("oidc token endpoint returned %d", resp.StatusCode)
	}
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.IDToken == "" {
		return domainauth.Identity{}, errors.New("oidc response missing id_token")
	}
	return o.VerifyIDToken(ctx, tok.IDToken, p.Nonce)
}

// VerifyIDToken verifies a raw OIDC JWT and maps it to a domain Identity.
func (o *OIDC) VerifyIDToken(ctx context.Context, rawToken, nonce string) (domainauth.Identity, error) {
	keys, err := o.loadKeys(ctx)
	if err != nil {
		return domainauth.Identity{}, err
	}
	now := o.now()
	claims, err := verifyJWT(rawToken, keys, o.cfg.Issuer, o.cfg.ClientID, nonce, now)
	if err != nil {
		return domainauth.Identity{}, err
	}
	sub, _ := claims["sub"].(string)
	name, _ := claims["name"].(string)
	email, _ := claims["email"].(string)
	exp, _ := numericClaim(claims["exp"])
	return domainauth.Identity{
		Subject:   sub,
		Name:      name,
		Email:     email,
		Role:      o.resolveRole(claims),
		Source:    domainauth.SourceOIDC,
		ExpiresAt: time.Unix(exp, 0).UTC(),
	}, nil
}

func (o *OIDC) resolveRole(claims map[string]any) domainauth.Role {
	groups := extractStrings(claims[o.cfg.RoleClaim])
	for _, g := range groups {
		if slices.Contains(o.cfg.AdminGroups, g) {
			return domainauth.RoleAdmin
		}
	}
	for _, g := range groups {
		if slices.Contains(o.cfg.OperatorGroups, g) {
			return domainauth.RoleOperator
		}
	}
	return o.cfg.DefaultRole
}

func (o *OIDC) discover(ctx context.Context) (*oidcMetadata, error) {
	o.mu.Lock()
	m := o.meta
	o.mu.Unlock()
	if m != nil {
		return m, nil
	}
	endpoint := strings.TrimRight(o.cfg.Issuer, "/") + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := o.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oidc discovery: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oidc discovery returned %d", resp.StatusCode)
	}
	var meta oidcMetadata
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&meta); err != nil {
		return nil, fmt.Errorf("decode oidc discovery: %w", err)
	}
	if meta.AuthEndpoint == "" || meta.TokenEndpoint == "" || meta.JWKSURI == "" {
		return nil, errors.New("incomplete oidc discovery document")
	}
	o.mu.Lock()
	o.meta = &meta
	o.mu.Unlock()
	return &meta, nil
}

func (o *OIDC) loadKeys(ctx context.Context) ([]jwk, error) {
	o.mu.Lock()
	if len(o.keys) > 0 && o.now().Before(o.keysUntil) {
		out := slices.Clone(o.keys)
		o.mu.Unlock()
		return out, nil
	}
	o.mu.Unlock()

	meta, err := o.discover(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, meta.JWKSURI, nil)
	if err != nil {
		return nil, err
	}
	resp, err := o.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch jwks: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jwks returned %d", resp.StatusCode)
	}
	var set jwkSet
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&set); err != nil {
		return nil, fmt.Errorf("decode jwks: %w", err)
	}
	o.mu.Lock()
	o.keys = set.Keys
	o.keysUntil = o.now().Add(15 * time.Minute)
	o.mu.Unlock()
	return set.Keys, nil
}

func (o *OIDC) prunePendingLocked() {
	cutoff := o.now().Add(-10 * time.Minute)
	for k, v := range o.pending {
		if v.CreatedAt.Before(cutoff) {
			delete(o.pending, k)
		}
	}
}

func extractStrings(raw any) []string {
	switch v := raw.(type) {
	case string:
		return []string{v}
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func randomURLToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
