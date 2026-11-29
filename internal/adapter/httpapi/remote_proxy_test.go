package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/live"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestRemoteNodeProxyLiveOfflineAndSSENodeFilter(t *testing.T) {
	broker := appfleet.NewBroker(3 * time.Second)
	hub := live.NewHub(16)
	h := httpapi.New(httpapi.Deps{
		FleetBroker: broker,
		Feed:        hub,
		Token:       "test-tok",
	})
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	// 1. Offline remote node returns 503 cleanly on proxied endpoints & IOC scan / bundle (Review Focus #5).
	for _, offlinePath := range []string{
		"/api/v1/kernel/live?node=offline-09",
		"/api/v1/forensics/ioc-scan?node=offline-09",
		"/api/v1/forensics/bundle?node=offline-09",
	} {
		resp, err := http.Get(ts.URL + offlinePath)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("offline %s status = %d, want 503", offlinePath, resp.StatusCode)
		}
	}

	// 2. Online remote node proxies live RPC cleanly.
	ctx := t.Context()
	go func() {
		for {
			req, err := broker.Poll(ctx, "worker-01")
			if err != nil {
				return
			}
			if req == nil {
				continue
			}
			payload, _ := json.Marshal(map[string]any{"remote_node": "worker-01", "method": req.Method, "params": json.RawMessage(req.Params)})
			broker.DeliverReply(domainfleet.RPCReply{RequestID: req.ID, NodeID: "worker-01", Status: 200, Payload: payload})
		}
	}()
	deadline := time.Now().Add(2 * time.Second)
	for !broker.OnlineTunnels()["worker-01"] && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	for _, tc := range []struct {
		path   string
		method string
	}{
		{"/api/v1/kernel/live?node=worker-01", domainfleet.RPCKernelLive},
		{"/api/v1/firewall/live?node=worker-01", domainfleet.RPCFirewallLive},
		{"/api/v1/memory/processes?node=worker-01", domainfleet.RPCMemoryProcesses},
		{"/api/v1/memory/processes/42?node=worker-01", domainfleet.RPCMemoryProcess},
		{"/api/v1/forensics/sweep?node=worker-01", domainfleet.RPCForensicsSweep},
		{"/api/v1/forensics/fim?node=worker-01", domainfleet.RPCForensicsFIM},
		{"/api/v1/hardening/posture?node=worker-01", domainfleet.RPCHardeningPosture},
		{"/api/v1/policies?node=worker-01", domainfleet.RPCPoliciesStatus},
	} {
		r, err := http.Get(ts.URL + tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.path, err)
		}
		var out map[string]any
		_ = json.NewDecoder(r.Body).Decode(&out)
		r.Body.Close()
		if r.StatusCode != http.StatusOK || out["method"] != tc.method {
			t.Fatalf("GET %s = %d %+v, want 200 method=%s", tc.path, r.StatusCode, out, tc.method)
		}
	}

	// 3. SSE /api/v1/stream?node=worker-01 filters out worker-02 entries server-side.
	sseCtx, sseCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer sseCancel()
	sseReq, _ := http.NewRequestWithContext(sseCtx, http.MethodGet, ts.URL+"/api/v1/stream?node=worker-01", nil)
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil {
		t.Fatal(err)
	}
	defer sseResp.Body.Close()
	go func() {
		time.Sleep(30 * time.Millisecond)
		hub.Publish(ledger.Entry{ID: "e-other", At: time.Now().UTC(), Node: "worker-02", Kind: ledger.KindExec, Severity: ledger.SeverityLow})
		hub.Publish(ledger.Entry{ID: "e-match", At: time.Now().UTC(), Node: "worker-01", Kind: ledger.KindExec, Severity: ledger.SeverityLow})
		time.Sleep(50 * time.Millisecond)
		sseCancel()
	}()
	buf := make([]byte, 4096)
	n, _ := sseResp.Body.Read(buf)
	chunk := string(buf[:n])
	// Read one more chunk if only ": open" arrived first.
	if !strings.Contains(chunk, "e-match") {
		n2, _ := sseResp.Body.Read(buf)
		chunk += string(buf[:n2])
	}
	if strings.Contains(chunk, "e-other") {
		t.Fatalf("SSE stream leaked worker-02 event: %s", chunk)
	}
	if !strings.Contains(chunk, "e-match") {
		t.Fatalf("SSE stream missed worker-01 event: %s", chunk)
	}
}
