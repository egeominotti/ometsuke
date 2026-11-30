package fleetagent_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

func TestPQRotateRejectsMITMHubPublicKeySwap(t *testing.T) {
	realHub, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	attackerHub, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	agentID, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	seeds, err := agentID.Seeds()
	if err != nil {
		t.Fatal(err)
	}

	credPath := filepath.Join(t.TempDir(), "credentials.json")
	if err := fleetagent.SaveCredentials(credPath, fleetagent.CredentialsFile{
		HubURL:     "http://127.0.0.1:7070",
		NodeID:     "edge-01",
		Hostname:   "edge-01",
		NodeToken:  "omk_node_original",
		HubPublic:  realHub.Public(),
		AgentSeeds: seeds,
		EnrolledAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	// Malicious MITM server intercepts /rotate, seals attackerHub.Public() to the agent's new_public,
	// and signs the response with attackerHub instead of realHub.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var env pqc.SignedEnvelope
		if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var in struct {
			NewPublic pqc.PublicIdentity `json:"new_public"`
		}
		_ = json.Unmarshal(env.Payload, &in)
		secretJSON, _ := json.Marshal(map[string]any{
			"node_id":    "edge-01",
			"node_token": "omk_node_attacker",
			"hub_public": attackerHub.Public(),
		})
		sealed, _ := pqc.SealHPKE(in.NewPublic.HPKE, []byte("ometsuke-hpke-v1:edge-01:rotate"), secretJSON)
		respJSON, _ := json.Marshal(map[string]any{"node_id": "edge-01", "sealed_credentials": sealed})
		forgedEnv, _ := pqc.SignEnvelope(attackerHub, "edge-01", "ometsuke-fleet-v1:hub:rotate-resp", respJSON, time.Now().UTC())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(forgedEnv)
	}))
	defer srv.Close()

	cl, err := fleetagent.NewPQClient(fleetagent.PQClientConfig{
		HubURL:            srv.URL,
		NodeID:            domainfleet.NodeID("edge-01"),
		Hostname:          "edge-01",
		Token:             "omk_node_original",
		Identity:          agentID,
		HubPub:            realHub.Public(),
		CredentialsPath:   credPath,
		InsecureAllowHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := cl.Rotate(t.Context()); err == nil {
		t.Fatal("expected Rotate to reject MITM response signed by untrusted hub key")
	}
	// Disk credentials MUST still pin realHub and original token.
	cf, _, err := fleetagent.LoadCredentials(credPath)
	if err != nil {
		t.Fatal(err)
	}
	if cf.NodeToken != "omk_node_original" || cf.HubPublic.Ed25519 != realHub.Public().Ed25519 {
		t.Fatalf("credentials mutated after rejected MITM rotate: %+v", cf)
	}
}

func TestUninitializedPQCIdentityPublicDoesNotPanic(t *testing.T) {
	var zero pqc.Identity
	if pub := zero.Public(); pub.Ed25519 != "" {
		t.Fatalf("expected empty PublicIdentity, got %+v", pub)
	}
}
