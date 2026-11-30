package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

func TestEvidenceBundleSanitizesHostnameAndFetchesRemotePIDMemory(t *testing.T) {
	broker := appfleet.NewBroker(3 * time.Second)
	h := httpapi.New(httpapi.Deps{
		FleetBroker: broker,
		Token:       "test-tok",
	})
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	var sawMemProc atomic.Bool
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
			var payload []byte
			switch req.Method {
			case domainfleet.RPCForensicsSweep:
				payload, _ = json.Marshal(forensics.HostSweepReport{
					CapturedAt: time.Now().UTC(),
					Hostname:   `evil"; filename="pwned.sh`,
				})
			case domainfleet.RPCMemoryProcess:
				sawMemProc.Store(true)
				payload, _ = json.Marshal(memmap.ProcessReport{
					CapturedAt: time.Now().UTC(),
					Hostname:   "worker-01",
					Live:       true,
					PID:        4242,
					Name:       "suspicious",
				})
			default:
				payload = []byte(`{}`)
			}
			broker.DeliverReply(domainfleet.RPCReply{RequestID: req.ID, NodeID: "worker-01", Status: 200, Payload: payload})
		}
	}()
	deadline := time.Now().Add(2 * time.Second)
	for !broker.OnlineTunnels()["worker-01"] && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	resp, err := http.Get(ts.URL + "/api/v1/forensics/bundle?node=worker-01&pid=4242")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	cd := resp.Header.Get("Content-Disposition")
	if strings.Contains(cd, `; filename="pwned`) || strings.Count(cd, `"`) != 2 || strings.ContainsAny(cd, "/\\") {
		t.Fatalf("Content-Disposition header not sanitized: %q", cd)
	}
	if !sawMemProc.Load() {
		t.Fatal("expected remote RPCMemoryProcess call for ?node=worker-01&pid=4242")
	}
}

func TestCreateTokenRejectsShellInjectableHubURL(t *testing.T) {
	st := &scopedAuditStore{}
	hubID, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	broker := appfleet.NewBroker(0)
	fleetPQ := appfleet.NewHubSecurity(hubID, st, broker, time.Now)
	h := httpapi.New(httpapi.Deps{
		FleetPQ: fleetPQ,
		Token:   "test-tok",
	})
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	badBody := `{"label":"bad","hub_url":"https://hub.example.com' | id #"}`
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/nodes/tokens", strings.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", ts.URL)
	req.Header.Set(httpapi.TokenHeader, "test-tok")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for shell-injectable hub_url", resp.StatusCode)
	}
}
