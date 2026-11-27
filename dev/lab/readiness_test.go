package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIngressReadinessRequiresTheGateway(t *testing.T) {
	t.Chdir(t.TempDir())
	const socket = "console.sock"
	ingress := httptest.NewServer(newLabIngress(socket))
	defer ingress.Close()
	dialer := new(net.Dialer)
	transport := &http.Transport{DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return dialer.DialContext(ctx, network, ingress.Listener.Addr().String())
	}}
	defer transport.CloseIdleConnections()
	previous := labHTTP
	labHTTP = &http.Client{Transport: transport}
	t.Cleanup(func() { labHTTP = previous })

	if err := run(t.Context(), []string{"ingress-ready"}); err == nil {
		t.Fatal("ingress reported ready with no gateway socket")
	}
	ln, clean, err := listenGatewaySocket(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer clean()
	gateway := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead || r.URL.Path != "/__dev/open" {
			t.Errorf("unexpected gateway probe %s %s", r.Method, r.URL.Path)
		}
		serveGatewayPage(w, r)
	})}
	go gateway.Serve(ln)
	defer gateway.Close()
	if err := run(t.Context(), []string{"ingress-ready"}); err != nil {
		t.Fatal(err)
	}
}
