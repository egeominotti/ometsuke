package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestBenchmarkSubcommandProducesSection7Report(t *testing.T) {
	cmd := exec.Command(binary, "benchmark", "-format", "json")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("ometsuke benchmark failed: %v\n%s", err, out)
	}
	var rep struct {
		Threshold  float64 `json:"threshold"`
		Strategies []struct {
			Strategy          string  `json:"strategy"`
			NoiseReductionPct float64 `json:"noise_reduction_pct"`
			Precision         float64 `json:"precision"`
			Recall            float64 `json:"recall"`
		} `json:"strategies"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("decode benchmark output: %v\n%s", err, out)
	}
	if len(rep.Strategies) != 3 || rep.Strategies[1].Strategy != "decision-graph+judge" {
		t.Fatalf("unexpected benchmark strategies: %+v", rep.Strategies)
	}
}

func TestTokenAuthRBACAndFleetHubEndToEnd(t *testing.T) {
	data := t.TempDir()
	t.Setenv("OMETSUKE_AUTH_TOKENS", "viewer-tok:viewer:bob@acme.io,admin-tok:admin:alice@acme.io")
	t.Setenv("OMETSUKE_FLEET_NODE_TOKEN", "fleet-secret-42")
	p := spawn(t, "-listen", testListenAddr, "-data", data, "-auth-mode", "token", "-docker", "off")
	waitAuthReady(t, p, "admin-tok")
	defer func() { _ = p.stop(5 * time.Second) }()

	// Unauthenticated API call gets 401.
	resp, err := client.Get(p.base + "/api/v1/auth/me")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /auth/me = %d, want 401", resp.StatusCode)
	}

	// Viewer reads identity and is refused admin mutation.
	req, _ := http.NewRequest(http.MethodGet, p.base+"/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer viewer-tok")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var me map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&me)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || me["role"] != "viewer" {
		t.Fatalf("viewer /auth/me = %d %v", resp.StatusCode, me)
	}

	polBody := `{"name":"ometsuke-watch-test","yaml":"apiVersion: cilium.io/v1alpha1","mode":"monitor","reason":"cluster baseline"}`
	reqDeny, _ := http.NewRequest(http.MethodPost, p.base+"/api/v1/nodes/all/policies", strings.NewReader(polBody))
	reqDeny.Header.Set("Authorization", "Bearer viewer-tok")
	reqDeny.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(reqDeny)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("viewer fleet policy mutation = %d, want 403", resp.StatusCode)
	}

	// Admin assigns a sealed cluster-wide watch policy.
	reqAllow, _ := http.NewRequest(http.MethodPost, p.base+"/api/v1/nodes/all/policies", strings.NewReader(polBody))
	reqAllow.Header.Set("Authorization", "Bearer admin-tok")
	reqAllow.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(reqAllow)
	if err != nil {
		t.Fatal(err)
	}
	var assigned map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&assigned)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || assigned["sealed_by"] != "alice@acme.io" {
		t.Fatalf("admin fleet policy = %d %v", resp.StatusCode, assigned)
	}

	// Node agent registers via heartbeat and forwards recorded events.
	hbReq, _ := http.NewRequest(http.MethodPost, p.base+"/api/v1/fleet/heartbeat",
		bytes.NewBufferString(`{"node_id":"lab-node-1","hostname":"lab-node-1.local","cluster":"prod","tetragon_version":"v1.8.0"}`))
	hbReq.Header.Set("Authorization", "Bearer fleet-secret-42")
	hbReq.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(hbReq)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("fleet heartbeat = %d, want 200", resp.StatusCode)
	}

	// Admin lists fleet nodes and sees lab-node-1 online.
	nodesReq, _ := http.NewRequest(http.MethodGet, p.base+"/api/v1/nodes", nil)
	nodesReq.Header.Set("Authorization", "Bearer admin-tok")
	resp, err = client.Do(nodesReq)
	if err != nil {
		t.Fatal(err)
	}
	var nodesResp struct {
		Nodes []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"nodes"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&nodesResp)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(nodesResp.Nodes) != 1 || nodesResp.Nodes[0].ID != "lab-node-1" || nodesResp.Nodes[0].Status != "online" {
		t.Fatalf("unexpected /api/v1/nodes: %d %+v", resp.StatusCode, nodesResp)
	}

	// Sealed E-7 action refuses PID 1 even for an admin.
	actReq, _ := http.NewRequest(http.MethodPost, p.base+"/api/v1/actions/execute",
		strings.NewReader(`{"kind":"kill-process","pid":1,"reason":"should be refused"}`))
	actReq.Header.Set("Authorization", "Bearer admin-tok")
	actReq.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(actReq)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("kill pid 1 status = %d, want 400", resp.StatusCode)
	}

	// Curated policy and graph catalogs are readable by viewers too.
	for _, tc := range []struct {
		path, key string
		want      int
	}{
		{"/api/v1/catalog/policies", "policies", 116},
		{"/api/v1/catalog/packs", "packs", 7},
		{"/api/v1/catalog/graphs", "graphs", 17},
	} {
		req, _ := http.NewRequest(http.MethodGet, p.base+tc.path, nil)
		req.Header.Set("Authorization", "Bearer viewer-tok")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string][]any
		_ = json.NewDecoder(resp.Body).Decode(&doc)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || len(doc[tc.key]) != tc.want {
			t.Fatalf("GET %s = %d len=%d, want %d", tc.path, resp.StatusCode, len(doc[tc.key]), tc.want)
		}
	}

	// Real-time kernel, firewall, memory, host DFIR and IOC hunt observatories answer with valid snapshots.
	for _, path := range []string{"/api/v1/kernel/live", "/api/v1/firewall/live", "/api/v1/memory/processes", "/api/v1/forensics/sweep", "/api/v1/forensics/ioc-scan"} {
		req, _ := http.NewRequest(http.MethodGet, p.base+path, nil)
		req.Header.Set("Authorization", "Bearer viewer-tok")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var snap map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&snap)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || (snap["captured_at"] == nil && snap["scanned_at"] == nil) {
			t.Fatalf("GET %s = %d body=%v", path, resp.StatusCode, snap)
		}
	}
}

func waitAuthReady(t *testing.T, p *proc, token string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-p.exited:
			t.Fatalf("ometsuke exited before it answered: %v\n%s", p.err, p.stderr.String())
		default:
		}
		if p.base == "" {
			match := listeningAddress.FindStringSubmatch(p.stderr.String())
			if match == nil {
				time.Sleep(25 * time.Millisecond)
				continue
			}
			p.base = "http://" + match[1]
		}
		req, _ := http.NewRequest(http.MethodGet, p.base+"/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("ometsuke with auth did not become ready:\n%s", p.stderr.String())
}
