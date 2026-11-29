package sshdeploy

import (
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
)

var (
	validUserRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)
	validHostRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,252}$`)
)

// ValidateTarget parses and strictly validates `[user@]host[:port]` (or `[user@][ipv6]:port`).
// Leading '-' and shell metacharacters are always rejected to prevent OpenSSH option injection.
func ValidateTarget(raw string) (Target, error) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(s, "-") || strings.ContainsAny(s, " \t\r\n;|&$`'\"<>\\") {
		return Target{}, fmt.Errorf("invalid ssh target %q", raw)
	}
	user := "root"
	if at := strings.IndexByte(s, '@'); at >= 0 {
		user = s[:at]
		s = s[at+1:]
	}
	if !validUserRe.MatchString(user) || strings.HasPrefix(user, "-") {
		return Target{}, fmt.Errorf("invalid ssh user %q", user)
	}
	host := s
	port := 22
	if strings.HasPrefix(s, "[") || strings.Count(s, ":") == 1 {
		h, pStr, err := net.SplitHostPort(s)
		if err != nil {
			return Target{}, fmt.Errorf("invalid host:port %q", raw)
		}
		host = h
		p, err := strconv.Atoi(pStr)
		if err != nil || p < 1 || p > 65535 {
			return Target{}, fmt.Errorf("invalid ssh port %q", pStr)
		}
		port = p
	}
	if net.ParseIP(host) == nil && !validHostRe.MatchString(host) {
		return Target{}, fmt.Errorf("invalid ssh host %q", host)
	}
	return Target{User: user, Host: host, Port: port}, nil
}

// ValidateJumpHost validates an optional ProxyJump specification.
func ValidateJumpHost(raw string) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	_, err := ValidateTarget(s)
	return err
}

func sanitizeExtraArgs(raw string) string {
	allowed := map[string]bool{
		"--allow-remote-actions": true,
		"--auto-suffix":          true,
		"--skip-tetragon":        true,
		"--insecure-allow-http":  true,
	}
	var out []string
	for _, f := range strings.Fields(raw) {
		if allowed[f] {
			out = append(out, f)
		}
	}
	return strings.Join(out, " ")
}
