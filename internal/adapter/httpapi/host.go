package httpapi

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// loopbackOnly answers 403 to any request whose Host is not a loopback IP
// literal or localhost, on any port. The API listens on loopback only, but a
// page on another origin could still reach it through DNS rebinding, which
// sends the attacker's host name; this refuses it.
func (s *server) loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopbackHost(r.Host) {
			detail := fmt.Sprintf("host %q is not a loopback address or localhost", r.Host)
			code := apitypes.ProblemCodeForbiddenHost
			s.writeProblem(w, r, apitypes.Problem{Status: http.StatusForbidden, Code: &code, Title: "Forbidden host", Detail: &detail})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// loopbackHost reports whether the host of a Host header, with or without a
// port, is localhost or a loopback IP.
func loopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
