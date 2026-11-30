package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

const (
	sessionCookieName = "ometsuke_session"
	stateCookieName   = "ometsuke_oidc_state"
	sessionTTL        = 8 * time.Hour
)

// StaticToken binds a bearer secret to a fixed Identity for non-interactive use.
type StaticToken struct {
	Token    string
	Identity domainauth.Identity
}

// Config configures the HTTP authenticator and RBAC middleware.
type Config struct {
	OIDC          *OIDC
	Tokens        []StaticToken
	SessionSecret []byte
	SecureCookie  bool
	Now           func() time.Time
}

// Authenticator verifies browser sessions and bearer tokens and enforces RBAC.
type Authenticator struct {
	oidc         *OIDC
	tokens       []StaticToken
	secret       []byte
	secureCookie bool
	now          func() time.Time
}

// NewAuthenticator creates an Authenticator from cfg.
func NewAuthenticator(cfg Config) (*Authenticator, error) {
	if cfg.OIDC == nil && len(cfg.Tokens) == 0 {
		return nil, errors.New("authenticator requires OIDC or at least one static token")
	}
	secret := cfg.SessionSecret
	if len(secret) > 0 && len(secret) < 32 {
		return nil, errors.New("session secret must be at least 32 bytes")
	}
	if len(secret) == 0 {
		secret = make([]byte, 32)
		_, _ = rand.Read(secret)
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &Authenticator{
		oidc:         cfg.OIDC,
		tokens:       cfg.Tokens,
		secret:       secret,
		secureCookie: cfg.SecureCookie,
		now:          now,
	}, nil
}

// Authenticate resolves the request's Identity from a Bearer token or signed session cookie.
func (a *Authenticator) Authenticate(r *http.Request) (domainauth.Identity, bool) {
	if raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); raw != "" && raw != r.Header.Get("Authorization") {
		if id, ok := a.matchStaticToken(raw); ok {
			return id, true
		}
		if a.oidc != nil {
			if id, err := a.oidc.VerifyIDToken(r.Context(), raw, ""); err == nil {
				return id, true
			}
		}
		return domainauth.Identity{}, false
	}
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return domainauth.Identity{}, false
	}
	id, err := a.verifyCookie(c.Value)
	if err != nil {
		return domainauth.Identity{}, false
	}
	return id, true
}

// HandleLogin starts the OIDC authorization code flow.
func (a *Authenticator) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if a.oidc == nil {
		http.Error(w, "OIDC is not configured", http.StatusNotFound)
		return
	}
	authURL, state, err := a.oidc.BeginLogin(r.Context())
	if err != nil {
		http.Error(w, "login unavailable", http.StatusBadGateway)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     stateCookieName,
		Value:    state,
		Path:     "/auth/callback",
		HttpOnly: true,
		Secure:   a.secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   600,
	})
	http.Redirect(w, r, authURL, http.StatusFound)
}

// HandleCallback finishes the OIDC flow and sets a signed session cookie.
func (a *Authenticator) HandleCallback(w http.ResponseWriter, r *http.Request) {
	if a.oidc == nil {
		http.Error(w, "OIDC is not configured", http.StatusNotFound)
		return
	}
	stateCookie, err := r.Cookie(stateCookieName)
	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if err != nil || state == "" || code == "" || subtle.ConstantTimeCompare([]byte(stateCookie.Value), []byte(state)) != 1 {
		http.Error(w, "invalid login callback", http.StatusBadRequest)
		return
	}
	id, err := a.oidc.Exchange(r.Context(), code, state)
	if err != nil {
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}
	exp := a.now().Add(sessionTTL)
	if !id.ExpiresAt.IsZero() && id.ExpiresAt.Before(exp) {
		exp = id.ExpiresAt
	}
	id.ExpiresAt = exp
	signed, err := a.signCookie(id)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    signed,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secureCookie,
		SameSite: http.SameSiteLaxMode,
		Expires:  exp,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

var logoutCrossOrigin = http.NewCrossOriginProtection()

// HandleLogout clears the session cookie (POST + same-origin only to prevent logout CSRF).
func (a *Authenticator) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if r != nil {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		if logoutCrossOrigin.Check(r) != nil {
			http.Error(w, "cross-origin logout refused", http.StatusForbidden)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

// IssueSessionCookie returns a signed cookie value for tests or local login flows.
func (a *Authenticator) IssueSessionCookie(id domainauth.Identity) (string, error) {
	return a.signCookie(id)
}

func (a *Authenticator) matchStaticToken(raw string) (domainauth.Identity, bool) {
	for _, st := range a.tokens {
		if st.Token != "" && subtle.ConstantTimeCompare([]byte(raw), []byte(st.Token)) == 1 {
			id := st.Identity
			id.Source = domainauth.SourceToken
			if id.Check(a.now()) == nil {
				return id, true
			}
		}
	}
	return domainauth.Identity{}, false
}

func (a *Authenticator) signCookie(id domainauth.Identity) (string, error) {
	payload, err := json.Marshal(id)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(encoded))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encoded + "." + sig, nil
}

func (a *Authenticator) verifyCookie(raw string) (domainauth.Identity, error) {
	encoded, sig, ok := strings.Cut(raw, ".")
	if !ok {
		return domainauth.Identity{}, errors.New("malformed cookie")
	}
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte(encoded))
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(sig), []byte(want)) != 1 {
		return domainauth.Identity{}, errors.New("invalid cookie signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return domainauth.Identity{}, err
	}
	var id domainauth.Identity
	if err := json.Unmarshal(payload, &id); err != nil {
		return domainauth.Identity{}, err
	}
	if err := id.Check(a.now()); err != nil {
		return domainauth.Identity{}, err
	}
	return id, nil
}
