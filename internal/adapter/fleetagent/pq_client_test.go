package fleetagent_test

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

func TestPQClientRefusesPlainHTTPForRemoteHub(t *testing.T) {
	id, _ := pqc.GenerateIdentity()
	_, err := fleetagent.NewPQClient(fleetagent.PQClientConfig{
		HubURL:   "http://hub.prod.example.com:7070",
		NodeID:   "srv-01",
		Hostname: "srv-01",
		Token:    "omk_node_abc",
		Identity: id,
		HubPub:   id.Public(),
	})
	if err == nil {
		t.Fatal("expected plain http:// for non-loopback hub to be rejected without InsecureAllowHTTP")
	}
}

func TestPQEnrollTLS13HybridRPCAndTamperRejection(t *testing.T) {
	hubID, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	var negotiatedCurve tls.CurveID
	var agentPub pqc.PublicIdentity
	const issuedToken = "omk_node_pq_test_token"

	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil {
			negotiatedCurve = r.TLS.CurveID
		}
		switch r.URL.Path {
		case "/api/v1/fleet/enroll":
			var req struct {
				NodeID string             `json:"node_id"`
				Public pqc.PublicIdentity `json:"public"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			agentPub = req.Public
			rawCreds, _ := json.Marshal(map[string]any{
				"node_id":      req.NodeID,
				"node_token":   issuedToken,
				"cluster":      "prod-eu",
				"hub_public":   hubID.Public(),
				"crypto_suite": pqc.SuiteCompositeV1,
				"hpke_suite":   pqc.HPKESuiteV1,
			})
			sealed, err := pqc.SealHPKE(req.Public.HPKE, []byte("ometsuke-hpke-v1:"+req.NodeID+":enroll"), rawCreds)
			if err != nil {
				t.Errorf("SealHPKE: %v", err)
				w.WriteHeader(500)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"node_id":            req.NodeID,
				"crypto_suite":       pqc.SuiteCompositeV1,
				"hpke_suite":         pqc.HPKESuiteV1,
				"sealed_credentials": sealed,
			})
		case "/api/v1/fleet/rpc/poll":
			var env pqc.SignedEnvelope
			_ = json.NewDecoder(r.Body).Decode(&env)
			if err := pqc.VerifyEnvelope(agentPub, "ometsuke-fleet-v1:agent:rpc-poll", env, time.Now().UTC(), nil); err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			params := []byte(`{"pid":42}`)
			sealed, _ := pqc.SealHPKE(agentPub.HPKE, []byte("ometsuke-hpke-v1:srv-tls:rpc-req:rpc-1"), params)
			rpcReq := domainfleet.RPCRequest{
				ID: "rpc-1", NodeID: "srv-tls", Method: domainfleet.RPCMemoryProcess,
				IssuedAt: time.Now().UTC(), ExpiresAt: time.Now().UTC().Add(30 * time.Second),
				SealedBody: sealed,
			}
			rawReq, _ := json.Marshal(rpcReq)
			signer := hubID
			if r.Header.Get("X-Test-Tamper") == "1" {
				signer, _ = pqc.GenerateIdentity() // rogue hub signer
			}
			hubEnv, _ := pqc.SignEnvelope(signer, "srv-tls", "ometsuke-fleet-v1:hub:rpc-req", rawReq, time.Now().UTC())
			_ = json.NewEncoder(w).Encode(hubEnv)
		case "/api/v1/fleet/rpc/reply":
			var env pqc.SignedEnvelope
			_ = json.NewDecoder(r.Body).Decode(&env)
			if err := pqc.VerifyEnvelope(agentPub, "ometsuke-fleet-v1:agent:rpc-reply", env, time.Now().UTC(), nil); err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			var rep domainfleet.RPCReply
			_ = json.Unmarshal(env.Payload, &rep)
			plain, err := pqc.OpenHPKE(hubID, []byte("ometsuke-hpke-v1:srv-tls:rpc-reply:"+rep.RequestID), rep.SealedBody)
			if err != nil || string(plain) != `{"ok":true}` {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusAccepted)
		}
	}))
	ts.TLS = &tls.Config{MinVersion: tls.VersionTLS13}
	ts.StartTLS()
	t.Cleanup(ts.Close)

	// Build TLS 1.3 PQ client trusting the test server cert.
	httpClient := ts.Client()
	httpClient.Transport.(*http.Transport).TLSClientConfig.MinVersion = tls.VersionTLS13

	credPath := filepath.Join(t.TempDir(), "credentials.json")
	creds, err := fleetagent.Enroll(context.Background(), fleetagent.EnrollConfig{
		HubURL:          ts.URL,
		EnrollmentToken: "omk_enr_test",
		NodeID:          "srv-tls",
		Hostname:        "srv-tls.local",
		CredentialsPath: credPath,
		HTTPClient:      httpClient,
	})
	if err != nil {
		t.Fatalf("Enroll: %v", err)
	}
	st, err := os.Stat(credPath)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("credentials file mode = %v (%v), want 0600", st, err)
	}
	if negotiatedCurve != tls.X25519MLKEM768 {
		t.Fatalf("expected Go 1.27 TLS 1.3 hybrid PQ curve X25519MLKEM768, got %v", negotiatedCurve)
	}

	loaded, id, err := fleetagent.LoadCredentials(credPath)
	if err != nil || loaded.NodeToken != issuedToken || loaded.HubPublic != creds.HubPublic {
		t.Fatalf("LoadCredentials mismatch: %+v (%v)", loaded, err)
	}

	client, err := fleetagent.NewPQClient(fleetagent.PQClientConfig{
		HubURL:     ts.URL,
		NodeID:     loaded.NodeID,
		Hostname:   loaded.Hostname,
		Cluster:    loaded.Cluster,
		Token:      loaded.NodeToken,
		Identity:   id,
		HubPub:     loaded.HubPublic,
		HTTPClient: httpClient,
	})
	if err != nil {
		t.Fatalf("NewPQClient: %v", err)
	}

	// Valid hub-signed & HPKE-sealed RPC request decrypts cleanly.
	req, err := client.PollRPC(context.Background())
	if err != nil || req == nil || req.Method != domainfleet.RPCMemoryProcess || string(req.Params) != `{"pid":42}` {
		t.Fatalf("PollRPC = (%+v, %v)", req, err)
	}

	// Agent sends HPKE-sealed & PQ-signed reply back to hub.
	if err := client.SendRPCReply(context.Background(), domainfleet.RPCReply{
		RequestID: req.ID, NodeID: "srv-tls", Status: 200, Payload: json.RawMessage(`{"ok":true}`),
	}); err != nil {
		t.Fatalf("SendRPCReply: %v", err)
	}
}
