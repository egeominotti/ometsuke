// Package dockerhttp connects local Docker adapters to the selected Unix socket.
package dockerhttp

import (
	"context"
	"net"
	"net/http"
	"time"
)

// New returns a client confined to path, including when the daemon redirects.
func New(path string) *http.Client {
	var dialer net.Dialer
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, "unix", path)
			},
			MaxIdleConns: 2, IdleConnTimeout: 30 * time.Second,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
