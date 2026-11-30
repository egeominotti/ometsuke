package bootstrap

import (
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"net"
	"strings"

	adapterauth "github.com/egeominotti/ometsuke/internal/adapter/auth"
	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

// AuthConfig holds optional OIDC/token authentication, RBAC and TLS settings.
// All fields remain comparable so Config stays comparable in tests.
type AuthConfig struct {
	Mode               string // "", "loopback", "oidc", "token"
	OIDCIssuer         string
	OIDCClientID       string
	OIDCClientSecret   Secret
	OIDCRedirectURL    string
	OIDCRoleClaim      string
	OIDCClusterClaim   string
	OIDCAdminGroups    string
	OIDCOperatorGroups string
	DefaultRole        domainauth.Role
	SessionSecret      Secret
	Tokens             Secret // comma-separated "token:role:subject" entries
	TLSCert            string
	TLSKey             string
	AllowedHosts       string
	AllowInsecureHTTP  bool
}

// Enabled reports whether network authentication (OIDC or static tokens) is active.
func (a AuthConfig) Enabled() bool {
	return a.Mode == "oidc" || a.Mode == "token"
}

func registerAuthFlags(fs *flag.FlagSet) {
	fs.String("auth-mode", "loopback", "authentication mode: loopback, oidc or bearer (OMETSUKE_AUTH_MODE)")
	fs.String("oidc-issuer", "", "OIDC issuer URL (OMETSUKE_OIDC_ISSUER)")
	fs.String("oidc-client-id", "", "OIDC client ID (OMETSUKE_OIDC_CLIENT_ID)")
	fs.String("oidc-redirect-url", "", "OIDC callback URL (OMETSUKE_OIDC_REDIRECT_URL)")
	fs.String("oidc-role-claim", "groups", "OIDC claim containing user groups (OMETSUKE_OIDC_ROLE_CLAIM)")
	fs.String("oidc-cluster-claim", "", "OIDC claim containing allowed tenant clusters; defaults to ometsuke_clusters (OMETSUKE_OIDC_CLUSTER_CLAIM)")
	fs.String("oidc-admin-groups", "", "comma-separated OIDC groups mapped to admin role (OMETSUKE_OIDC_ADMIN_GROUPS)")
	fs.String("oidc-operator-groups", "", "comma-separated OIDC groups mapped to operator role (OMETSUKE_OIDC_OPERATOR_GROUPS)")
	fs.String("auth-default-role", "viewer", "default role for authenticated OIDC users (OMETSUKE_AUTH_DEFAULT_ROLE)")
	fs.String("tls-cert", "", "path to TLS certificate PEM file (OMETSUKE_TLS_CERT)")
	fs.String("tls-priv", "", "path to TLS private PEM file (OMETSUKE_TLS_PRIV)")
	fs.String("allowed-hosts", "", "comma-separated Host headers permitted when auth is enabled (OMETSUKE_ALLOWED_HOSTS)")
	fs.Bool("allow-insecure-http", false, "allow non-loopback HTTP without TLS when behind a TLS reverse proxy (OMETSUKE_ALLOW_INSECURE_HTTP)")
}

func (s sources) resolveAuth(cfg *Config) error {
	mode, name := s.str("auth-mode", "OMETSUKE_AUTH_MODE", "")
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "bearer" {
		mode = "token"
	}
	switch mode {
	case "", "loopback", "oidc", "token":
	default:
		return fmt.Errorf("%s must be loopback, oidc or bearer", name)
	}
	a := AuthConfig{Mode: mode}
	a.OIDCIssuer, _ = s.str("oidc-issuer", "OMETSUKE_OIDC_ISSUER", "")
	a.OIDCClientID, _ = s.str("oidc-client-id", "OMETSUKE_OIDC_CLIENT_ID", "")
	a.OIDCRedirectURL, _ = s.str("oidc-redirect-url", "OMETSUKE_OIDC_REDIRECT_URL", "")
	a.OIDCRoleClaim, _ = s.str("oidc-role-claim", "OMETSUKE_OIDC_ROLE_CLAIM", "")
	a.OIDCClusterClaim, _ = s.str("oidc-cluster-claim", "OMETSUKE_OIDC_CLUSTER_CLAIM", "")
	a.OIDCAdminGroups, _ = s.str("oidc-admin-groups", "OMETSUKE_OIDC_ADMIN_GROUPS", "")
	a.OIDCOperatorGroups, _ = s.str("oidc-operator-groups", "OMETSUKE_OIDC_OPERATOR_GROUPS", "")
	var err error
	if defRoleRaw, roleName, ok := s.get("auth-default-role", "OMETSUKE_AUTH_DEFAULT_ROLE"); ok && defRoleRaw != "" {
		defRole, rerr := domainauth.ParseRole(defRoleRaw)
		if rerr != nil {
			return fmt.Errorf("%s: %w", roleName, rerr)
		}
		a.DefaultRole = defRole
	}
	if a.OIDCClientSecret, err = s.secret("OMETSUKE_OIDC_CLIENT_SECRET"); err != nil {
		return err
	}
	if a.SessionSecret, err = s.secret("OMETSUKE_SESSION_SECRET"); err != nil {
		return err
	}
	if a.Tokens, err = s.secret("OMETSUKE_AUTH_TOKENS"); err != nil {
		return err
	}
	if cfg.FleetNodeToken, err = s.secret("OMETSUKE_FLEET_NODE_TOKEN"); err != nil {
		return err
	}
	a.TLSCert, _ = s.str("tls-cert", "OMETSUKE_TLS_CERT", "")
	a.TLSKey, _ = s.str("tls-priv", "OMETSUKE_TLS_PRIV", "")
	if a.TLSKey == "" {
		a.TLSKey, _ = s.str("", "OMETSUKE_TLS_KEY", "")
	}
	a.AllowedHosts, _ = s.str("allowed-hosts", "OMETSUKE_ALLOWED_HOSTS", "")
	if raw, bname, ok := s.get("allow-insecure-http", "OMETSUKE_ALLOW_INSECURE_HTTP"); ok {
		v, err := parseStrictBool(raw)
		if err != nil {
			return fmt.Errorf("%s must be true or false", bname)
		}
		a.AllowInsecureHTTP = v
	}
	if (a.TLSCert == "") != (a.TLSKey == "") {
		return errors.New("give both -tls-cert and -tls-priv, or neither")
	}
	if a.Mode == "oidc" && (a.OIDCIssuer == "" || a.OIDCClientID == "" || a.OIDCRedirectURL == "") {
		return errors.New("oidc auth mode requires -oidc-issuer, -oidc-client-id and -oidc-redirect-url")
	}
	if a.Mode == "token" && !a.Tokens.Set() {
		return errors.New("token auth mode requires OMETSUKE_AUTH_TOKENS")
	}
	cfg.Auth = a
	return validateListenWithAuth(cfg.Listen, a)
}

func validateListenWithAuth(addr string, a AuthConfig) error {
	if err := ValidateListen(addr); err == nil {
		return nil
	} else if !a.Enabled() {
		return err
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return fmt.Errorf("-listen %q must be host:port", addr)
	}
	_ = host
	if a.TLSCert == "" && !a.AllowInsecureHTTP {
		return fmt.Errorf("-listen %q is not loopback: configure -tls-cert and -tls-priv (or -allow-insecure-http behind a TLS proxy)", addr)
	}
	return nil
}

func wireAuth(cfg AuthConfig) (httpapi.AuthHandler, error) {
	if !cfg.Enabled() {
		return nil, nil
	}
	var oidc *adapterauth.OIDC
	var err error
	if cfg.Mode == "oidc" {
		oidc, err = adapterauth.NewOIDC(adapterauth.OIDCConfig{
			Issuer:         cfg.OIDCIssuer,
			ClientID:       cfg.OIDCClientID,
			ClientSecret:   cfg.OIDCClientSecret.Reveal(),
			RedirectURL:    cfg.OIDCRedirectURL,
			RoleClaim:      cfg.OIDCRoleClaim,
			ClusterClaim:   cfg.OIDCClusterClaim,
			AdminGroups:    splitCSV(cfg.OIDCAdminGroups),
			OperatorGroups: splitCSV(cfg.OIDCOperatorGroups),
			DefaultRole:    cfg.DefaultRole,
		})
		if err != nil {
			return nil, err
		}
	}
	tokens, err := parseStaticTokens(cfg.Tokens.Reveal())
	if err != nil {
		return nil, err
	}
	return adapterauth.NewAuthenticator(adapterauth.Config{
		OIDC:          oidc,
		Tokens:        tokens,
		SessionSecret: []byte(cfg.SessionSecret.Reveal()),
		SecureCookie:  cfg.TLSCert != "" || !cfg.AllowInsecureHTTP,
	})
}

func wrapTLS(ln net.Listener, cfg AuthConfig) (net.Listener, error) {
	if cfg.TLSCert == "" {
		return ln, nil
	}
	cert, err := tls.LoadX509KeyPair(cfg.TLSCert, cfg.TLSKey)
	if err != nil {
		return nil, fmt.Errorf("load TLS certificate: %w", err)
	}
	tlsCfg := &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{cert},
	}
	return tls.NewListener(ln, tlsCfg), nil
}

func parseStaticTokens(raw string) ([]adapterauth.StaticToken, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var out []adapterauth.StaticToken
	for entry := range strings.SplitSeq(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		parts := strings.SplitN(entry, ":", 4)
		if len(parts) < 3 || parts[0] == "" || parts[2] == "" {
			return nil, errors.New("OMETSUKE_AUTH_TOKENS entries must have the form token:role:subject[:cluster1|cluster2]")
		}
		role, err := domainauth.ParseRole(parts[1])
		if err != nil {
			return nil, err
		}
		var clusters []string
		if len(parts) == 4 {
			rawClusters := strings.TrimSpace(parts[3])
			if rawClusters != "*" {
				clusters = domainauth.NormalizeClusters(strings.FieldsFunc(rawClusters, func(r rune) bool {
					return r == '|' || r == ';'
				}))
				if len(clusters) == 0 {
					return nil, fmt.Errorf("OMETSUKE_AUTH_TOKENS entry for %q has empty cluster scope; omit the trailing ':' or specify '*' for global access", parts[2])
				}
			}
		}
		out = append(out, adapterauth.StaticToken{
			Token: parts[0],
			Identity: domainauth.Identity{
				Subject:         parts[2],
				Name:            parts[2],
				Role:            role,
				Source:          domainauth.SourceToken,
				AllowedClusters: clusters,
			},
		})
	}
	return out, nil
}

func splitCSV(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func parseStrictBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes":
		return true, nil
	case "false", "0", "no":
		return false, nil
	default:
		return false, errors.New("invalid boolean")
	}
}
