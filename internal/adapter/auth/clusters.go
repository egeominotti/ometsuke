package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

const clusterGroupPrefix = "ometsuke-cluster:"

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

func (o *OIDC) resolveClusters(claims map[string]any) ([]string, error) {
	explicitClaim := strings.TrimSpace(o.cfg.ClusterClaim)
	claimName := explicitClaim
	if claimName == "" {
		claimName = "ometsuke_clusters"
	}
	rawClaim, hasClaim := claims[claimName]
	var raw []string
	if hasClaim {
		raw = append(raw, extractStrings(rawClaim)...)
	}
	hasClusterGroup := false
	for _, g := range extractStrings(claims[o.cfg.RoleClaim]) {
		if after, ok := strings.CutPrefix(strings.TrimSpace(g), clusterGroupPrefix); ok {
			hasClusterGroup = true
			if c := strings.TrimSpace(after); c != "" {
				raw = append(raw, c)
			}
		}
	}
	for _, item := range raw {
		if strings.TrimSpace(item) == "*" {
			return nil, nil
		}
	}
	clusters := domainauth.NormalizeClusters(raw)
	if len(clusters) == 0 && (explicitClaim != "" || hasClaim || hasClusterGroup) {
		return nil, errors.New("oidc tenant cluster scope claim is empty or invalid")
	}
	return clusters, nil
}

func validateDiscoveryMeta(expectedIssuer string, meta oidcMetadata) error {
	if meta.AuthEndpoint == "" || meta.TokenEndpoint == "" || meta.JWKSURI == "" {
		return errors.New("incomplete oidc discovery document")
	}
	if strings.TrimRight(meta.Issuer, "/") != strings.TrimRight(expectedIssuer, "/") {
		return errors.New("oidc discovery issuer mismatch")
	}
	for _, pair := range [][2]string{
		{"authorization_endpoint", meta.AuthEndpoint},
		{"token_endpoint", meta.TokenEndpoint},
		{"jwks_uri", meta.JWKSURI},
	} {
		if err := validateEndpointURL(pair[0], pair[1]); err != nil {
			return err
		}
	}
	return nil
}

func validateEndpointURL(field, raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid oidc %s url", field)
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" {
		host := u.Hostname()
		if strings.EqualFold(host, "localhost") {
			return nil
		}
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return nil
		}
	}
	return fmt.Errorf("oidc %s must use https (or loopback http)", field)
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
