// Package serviceurl checks the destination of a credentialed model request
// and builds hardened HTTP transports that keep plain HTTP localhost on loopback.
package serviceurl

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Base accepts HTTPS and HTTP on loopback, without embedded credentials, a
// query, or a fragment. A configured path prefix is preserved.
func Base(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", false
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if u.Scheme != "https" && !(u.Scheme == "http" && (strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback()))) {
		return "", false
	}
	return strings.TrimSuffix(u.String(), "/"), true
}

// NewTransport returns an HTTP transport that pins "localhost" dials directly
// to loopback (127.0.0.1 / ::1) and bounds TLS handshake and response header size.
func NewTransport() *http.Transport {
	return &http.Transport{
		DialContext:            dialEndpoint,
		ForceAttemptHTTP2:      true,
		TLSHandshakeTimeout:    10 * time.Second,
		IdleConnTimeout:        90 * time.Second,
		MaxIdleConns:           16,
		MaxResponseHeaderBytes: 64 << 10,
	}
}

func dialEndpoint(ctx context.Context, network, address string) (net.Conn, error) {
	// A plain HTTP localhost credential must stay on loopback even on hosts
	// whose name resolver has a custom entry for localhost.
	d := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	host, port, err := net.SplitHostPort(address)
	if err == nil && strings.EqualFold(host, "localhost") {
		conn, err4 := d.DialContext(ctx, network, net.JoinHostPort("127.0.0.1", port))
		if err4 == nil || ctx.Err() != nil {
			return conn, err4
		}
		conn6, err6 := d.DialContext(ctx, network, net.JoinHostPort("::1", port))
		if err6 == nil {
			return conn6, nil
		}
		return nil, err4
	}
	return d.DialContext(ctx, network, address)
}
