// Package serviceurl checks the destination of a credentialed model request
// and builds hardened HTTP transports that keep plain HTTP localhost on loopback.
package serviceurl

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

var imdsV6 = netip.MustParseAddr("fd00:ec2::254")

// SafeDialer returns a net.Dialer that blocks link-local and Cloud IMDS endpoints
// (169.254.0.0/16, fe80::/10, fd00:ec2::254, multicast, unspecified) at dial time
// after DNS resolution, preventing DNS rebinding SSRF to cloud metadata services.
func SafeDialer(timeout time.Duration) *net.Dialer {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
		Control:   rejectBlockedDest,
	}
}

func rejectBlockedDest(_ string, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return errors.New("invalid destination address")
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return errors.New("invalid destination IP")
	}
	addr = addr.Unmap()
	if addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() || addr == imdsV6 {
		return errors.New("refusing link-local or cloud metadata destination")
	}
	return nil
}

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
// to loopback (127.0.0.1 / ::1), enforces TLS 1.2+, blocks link-local/IMDS SSRF,
// and bounds TLS handshake and response header size.
func NewTransport() *http.Transport {
	return &http.Transport{
		DialContext:            dialEndpoint,
		ForceAttemptHTTP2:      true,
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout:    10 * time.Second,
		IdleConnTimeout:        90 * time.Second,
		MaxIdleConns:           16,
		MaxResponseHeaderBytes: 64 << 10,
	}
}

func dialEndpoint(ctx context.Context, network, address string) (net.Conn, error) {
	// A plain HTTP localhost credential must stay on loopback even on hosts
	// whose name resolver has a custom entry for localhost.
	d := SafeDialer(10 * time.Second)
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
