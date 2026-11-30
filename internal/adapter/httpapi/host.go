package httpapi

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// loopbackOnly answers 403 to any request whose Host is not a loopback IP
// literal or localhost, on any port. The API listens on loopback only, but a
// page on another origin could still reach it through DNS rebinding, which
// sends the attacker's host name; this refuses it.
func (s *server) loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostAllowed(r.Host) {
			detail := fmt.Sprintf("host %q is not allowed", r.Host)
			code := apitypes.ProblemCodeForbiddenHost
			s.writeProblem(w, r, apitypes.Problem{Status: http.StatusForbidden, Code: &code, Title: "Forbidden host", Detail: &detail})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) hostAllowed(hostport string) bool {
	host, port, ok := parseHostHeader(hostport)
	if !ok {
		return false
	}
	if isLoopbackName(host) {
		return true
	}
	if s.auth == nil || len(s.allowedHosts) == 0 {
		return false
	}
	for _, allowed := range s.allowedHosts {
		ah, ap, aok := parseHostHeader(strings.TrimSpace(allowed))
		if !aok {
			continue
		}
		if ap != "" {
			if strings.EqualFold(ah, host) && ap == port {
				return true
			}
			continue
		}
		if strings.EqualFold(ah, host) {
			return true
		}
	}
	return false
}

// loopbackHost reports whether the host of a Host header, with or without a
// valid numeric port, is localhost or a loopback IP.
func loopbackHost(hostport string) bool {
	host, _, ok := parseHostHeader(hostport)
	return ok && isLoopbackName(host)
}

func isLoopbackName(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func parseHostHeader(raw string) (host, port string, ok bool) {
	if raw == "" || strings.ContainsAny(raw, " \t\r\n/\\@") {
		return "", "", false
	}
	if strings.HasPrefix(raw, "[") {
		if strings.HasSuffix(raw, "]") {
			ip := raw[1 : len(raw)-1]
			if net.ParseIP(ip) == nil || !strings.Contains(ip, ":") {
				return "", "", false
			}
			return ip, "", true
		}
		h, p, err := net.SplitHostPort(raw)
		if err != nil || net.ParseIP(h) == nil || !strings.Contains(h, ":") || !validHostPort(p) {
			return "", "", false
		}
		return h, p, true
	}
	if strings.Count(raw, ":") > 1 {
		return "", "", false
	}
	if strings.Contains(raw, ":") {
		h, p, err := net.SplitHostPort(raw)
		if err != nil || h == "" || !validHostPort(p) {
			return "", "", false
		}
		return h, p, true
	}
	return raw, "", true
}

func validHostPort(p string) bool {
	if p == "" {
		return false
	}
	n, err := strconv.Atoi(p)
	return err == nil && n >= 1 && n <= 65535 && strconv.Itoa(n) == p
}
