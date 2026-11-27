package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httputil"
	"time"
)

const gatewaySocketPath = "/lab-data/gateway/console.sock"
const ingressAddr = ":17070"

// The published container can connect only to the gateway socket. Host,
// Origin and session headers are checked by the gateway in the isolated lab.
func serveIngress(ctx context.Context) error {
	ln, err := net.Listen("tcp", ingressAddr)
	if err != nil {
		return err
	}
	return serveLabHTTP(ctx, ln, newLabIngress(gatewaySocketPath))
}

func newLabIngress(socket string) http.Handler {
	dialer := net.Dialer{Timeout: 3 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", socket)
		},
		IdleConnTimeout: time.Minute,
	}
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme = "http"
			pr.Out.URL.Host = "gateway"
			pr.Out.Host = pr.In.Host
		},
		Transport:     transport,
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			gatewayError(w, "The lab gateway is starting. Try again shortly.", http.StatusBadGateway)
		},
	}
}

func serveLabHTTP(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{
		Handler: h, BaseContext: func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 32 << 10,
	}
	stop := context.AfterFunc(ctx, func() { _ = srv.Close() })
	defer stop()
	err := srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) && ctx.Err() != nil {
		return nil
	}
	return err
}
