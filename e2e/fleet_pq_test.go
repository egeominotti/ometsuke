package e2e

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func generateTestCert(t *testing.T, dir string) (certPath, keyPath string, caPool *x509.CertPool) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "ometsuke-e2e-hub"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:              []string{"localhost"},
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	certPath = filepath.Join(dir, "hub.crt")
	keyPath = filepath.Join(dir, "hub.key")
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	caPool = x509.NewCertPool()
	caPool.AppendCertsFromPEM(certPEM)
	return certPath, keyPath, caPool
}

func TestFleetPQEnrollTLS13HybridRPCAndRevokeEndToEnd(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "hub-data")
	certPath, keyPath, caPool := generateTestCert(t, dir)

	t.Setenv("OMETSUKE_AUTH_TOKENS", "pq-admin-tok:admin:secops@acme.io")
	p := spawn(t,
		"-listen", testListenAddr,
		"-data", data,
		"-auth-mode", "token",
		"-tls-cert", certPath,
		"-tls-priv", keyPath,
		"-mcp",
		"-docker", "off",
	)
	defer func() { _ = p.stop(5 * time.Second) }()

	tlsClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS13,
				RootCAs:    caPool,
			},
		},
	}

	// Wait for HTTPS hub address and readiness.
	var hubBase string
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-p.exited:
			t.Fatalf("hub exited early: %v\n%s", p.err, p.stderr.String())
		default:
		}
		if match := listeningAddress.FindStringSubmatch(p.stderr.String()); match != nil {
			hubBase = "https://" + match[1]
			req, _ := http.NewRequest(http.MethodGet, hubBase+"/api/v1/auth/me", nil)
			req.Header.Set("Authorization", "Bearer pq-admin-tok")
			resp, err := tlsClient.Do(req)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					break
				}
			}
		}
		time.Sleep(40 * time.Millisecond)
	}
	if hubBase == "" {
		t.Fatalf("TLS hub did not become ready:\n%s", p.stderr.String())
	}

	// 1. Admin creates a Post-Quantum enrollment token via POST /api/v1/nodes/tokens.
	tokReq, _ := http.NewRequest(http.MethodPost, hubBase+"/api/v1/nodes/tokens",
		strings.NewReader(`{"label":"pq-e2e-fleet","cluster":"prod-eu","max_uses":0,"ttl_hours":24}`))
	tokReq.Header.Set("Authorization", "Bearer pq-admin-tok")
	tokReq.Header.Set("Content-Type", "application/json")
	tokResp, err := tlsClient.Do(tokReq)
	if err != nil {
		t.Fatal(err)
	}
	var tokDoc struct {
		Token          string `json:"token"`
		InstallCommand string `json:"install_command"`
	}
	_ = json.NewDecoder(tokResp.Body).Decode(&tokDoc)
	tokResp.Body.Close()
	if tokResp.StatusCode != http.StatusCreated || tokDoc.Token == "" || !strings.Contains(tokDoc.InstallCommand, "install.sh") {
		t.Fatalf("create enrollment token failed: %d %+v", tokResp.StatusCode, tokDoc)
	}

	// 2. Run real `ometsuke agent enroll` against the HTTPS TLS 1.3 hub.
	credPath := filepath.Join(dir, "agent-creds.json")
	enrollCmd := exec.Command(binary, "agent", "enroll",
		"-hub", hubBase,
		"-token", tokDoc.Token,
		"-node-id", "pq-e2e-01",
		"-cluster", "prod-eu",
		"-credentials", credPath,
		"-hub-ca", certPath,
	)
	if out, err := enrollCmd.CombinedOutput(); err != nil {
		t.Fatalf("ometsuke agent enroll failed: %v\n%s", err, out)
	}
	if info, err := os.Stat(credPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 credentials file, got err=%v perm=%o", err, info.Mode().Perm())
	}

	// 3. Launch real `ometsuke agent` with PQ credentials & Reverse RPC tunnel.
	agentCmd := exec.Command(binary, "agent",
		"-credentials", credPath,
		"-hub-ca", certPath,
		"-tetragon", "unix://"+filepath.Join(dir, "no-tetragon.sock"),
		"-docker", "off",
		"-heartbeat", "1s",
	)
	var agentLog bytes.Buffer
	agentCmd.Stdout = &agentLog
	agentCmd.Stderr = &agentLog
	if err := agentCmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = agentCmd.Process.Kill()
		_ = agentCmd.Wait()
	}()

	// 4. Wait for node to appear online with PQ-HYBRID suite, TLS 1.3 X25519MLKEM768, and live reverse tunnel.
	var foundNode struct {
		ID          string `json:"id"`
		Cluster     string `json:"cluster"`
		Status      string `json:"status"`
		TunnelLive  bool   `json:"tunnel_live"`
		CryptoSuite string `json:"crypto_suite"`
		TLSKex      string `json:"tls_kex"`
	}
	pollEnd := time.Now().Add(10 * time.Second)
	for time.Now().Before(pollEnd) {
		req, _ := http.NewRequest(http.MethodGet, hubBase+"/api/v1/nodes/page?q=pq-e2e-01", nil)
		req.Header.Set("Authorization", "Bearer pq-admin-tok")
		resp, err := tlsClient.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			var page struct {
				Nodes []struct {
					ID          string `json:"id"`
					Cluster     string `json:"cluster"`
					Status      string `json:"status"`
					TunnelLive  bool   `json:"tunnel_live"`
					CryptoSuite string `json:"crypto_suite"`
					TLSKex      string `json:"tls_kex"`
				} `json:"nodes"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&page)
			resp.Body.Close()
			if len(page.Nodes) == 1 && page.Nodes[0].TunnelLive && page.Nodes[0].TLSKex != "" {
				foundNode = page.Nodes[0]
				break
			}
		} else if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(150 * time.Millisecond)
	}
	if foundNode.ID != "pq-e2e-01" || !foundNode.TunnelLive {
		t.Fatalf("pq-e2e-01 tunnel did not come up: %+v\nagent log:\n%s", foundNode, agentLog.String())
	}
	if foundNode.CryptoSuite != "composite-ed25519-mldsa65-v1" {
		t.Fatalf("crypto_suite = %q, want composite-ed25519-mldsa65-v1", foundNode.CryptoSuite)
	}
	if foundNode.TLSKex != "X25519MLKEM768" {
		t.Fatalf("tls_kex = %q, want X25519MLKEM768", foundNode.TLSKex)
	}

	// 5. Proxy live read-only inspections over the Post-Quantum HPKE reverse RPC tunnel.
	for _, path := range []string{
		"/api/v1/kernel/live?node=pq-e2e-01",
		"/api/v1/forensics/fim?node=pq-e2e-01",
		"/api/v1/hardening/posture?node=pq-e2e-01",
	} {
		req, _ := http.NewRequest(http.MethodGet, hubBase+path, nil)
		req.Header.Set("Authorization", "Bearer pq-admin-tok")
		resp, err := tlsClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s failed: %v", path, err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || len(raw) < 20 {
			t.Fatalf("GET %s = %d body=%s", path, resp.StatusCode, string(raw))
		}
	}

	// 6. Verify MCP fleet_nodes reports pq-e2e-01 over the real HTTPS hub.
	mcpReq, _ := http.NewRequest(http.MethodPost, hubBase+"/mcp",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"fleet_nodes","arguments":{"q":"pq-e2e-01"}}}`))
	mcpReq.Header.Set("Authorization", "Bearer pq-admin-tok")
	mcpReq.Header.Set("Content-Type", "application/json")
	mcpReq.Header.Set("Accept", "application/json, text/event-stream")
	mcpResp, err := tlsClient.Do(mcpReq)
	if err != nil {
		t.Fatal(err)
	}
	mcpRaw, _ := io.ReadAll(mcpResp.Body)
	mcpResp.Body.Close()
	if mcpResp.StatusCode != http.StatusOK || !strings.Contains(string(mcpRaw), "pq-e2e-01") {
		t.Fatalf("POST /mcp fleet_nodes = %d body=%s", mcpResp.StatusCode, string(mcpRaw))
	}

	// 7. Revoke node via DELETE /api/v1/nodes/{id}: tunnel immediately severed -> 503.
	delReq, _ := http.NewRequest(http.MethodDelete, hubBase+"/api/v1/nodes/pq-e2e-01", strings.NewReader("{}"))
	delReq.Header.Set("Authorization", "Bearer pq-admin-tok")
	delReq.Header.Set("Content-Type", "application/json")
	delResp, err := tlsClient.Do(delReq)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE /api/v1/nodes/pq-e2e-01 = %d, want 200", delResp.StatusCode)
	}

	afterReq, _ := http.NewRequest(http.MethodGet, hubBase+"/api/v1/kernel/live?node=pq-e2e-01", nil)
	afterReq.Header.Set("Authorization", "Bearer pq-admin-tok")
	afterResp, err := tlsClient.Do(afterReq)
	if err != nil {
		t.Fatal(err)
	}
	afterResp.Body.Close()
	if afterResp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("proxied call after revoke = %d, want 503", afterResp.StatusCode)
	}
}
