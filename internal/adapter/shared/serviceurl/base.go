// Package serviceurl checks the destination of a credentialed model request.
package serviceurl

import (
	"net"
	"net/url"
	"strings"
)

// Base accepts HTTPS and HTTP on loopback, without embedded credentials, a
// query, or a fragment. A configured path prefix is preserved.
func Base(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", false
	}
	host := u.Hostname()
	if u.Scheme != "https" && !(u.Scheme == "http" && (host == "localhost" || net.ParseIP(host).IsLoopback())) {
		return "", false
	}
	return strings.TrimSuffix(u.String(), "/"), true
}
