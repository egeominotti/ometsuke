package auth

import (
	"crypto/rand"
	"encoding/base64"
	"strings"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

const clusterGroupPrefix = "ometsuke-cluster:"

func (o *OIDC) resolveClusters(claims map[string]any) []string {
	claimName := strings.TrimSpace(o.cfg.ClusterClaim)
	if claimName == "" {
		claimName = "ometsuke_clusters"
	}
	var raw []string
	raw = append(raw, extractStrings(claims[claimName])...)
	for _, g := range extractStrings(claims[o.cfg.RoleClaim]) {
		if after, ok := strings.CutPrefix(strings.TrimSpace(g), clusterGroupPrefix); ok {
			if c := strings.TrimSpace(after); c != "" {
				raw = append(raw, c)
			}
		}
	}
	return domainauth.NormalizeClusters(raw)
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
