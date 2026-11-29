package e2e

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGovernanceAIGuardFourEyesComplianceAndGitOps(t *testing.T) {
	if testing.Short() {
		t.Skip("binary E2E skipped under -short")
	}
	h := start(t, "", "-replay", "../testdata/recordings/lab-docker-exec.jsonl", "-mcp")

	do := func(method, path, body string) (int, http.Header, []byte) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, h.base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if method != http.MethodGet {
			req.Header.Set("Origin", h.base)
			req.Header.Set("Sec-Fetch-Site", "same-origin")
			req.Header.Set("Ometsuke-Token", h.token())
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header, raw
	}

	// 1. AI Agents endpoint responds cleanly
	code, _, raw := do(http.MethodGet, "/api/v1/ai-agents", "")
	if code != http.StatusOK || !strings.Contains(string(raw), `"recommended_pack":"ai-agent-runtime-guard"`) {
		t.Fatalf("GET /api/v1/ai-agents = %d %s", code, string(raw))
	}

	// 2. Lateral movement correlation responds cleanly
	code, _, raw = do(http.MethodGet, "/api/v1/nodes/lateral-movement", "")
	if code != http.StatusOK || !strings.Contains(string(raw), `"edges"`) {
		t.Fatalf("GET /api/v1/nodes/lateral-movement = %d %s", code, string(raw))
	}

	// 3. Four-Eyes approval: create -> block self-cosign -> verify Ed25519 cosign
	code, _, raw = do(http.MethodPost, "/api/v1/seals/approvals", `{"kind":"policy-enforce","subject":"ometsuke-ai-agent-credential-read","reason":"monitor period verified","actor":"alice@acme.io"}`)
	if code != http.StatusCreated {
		t.Fatalf("create seal = %d %s", code, string(raw))
	}
	var created struct {
		ID           string `json:"id"`
		ChallengeHex string `json:"challenge_hex"`
	}
	_ = json.Unmarshal(raw, &created)

	code, _, _ = do(http.MethodPost, "/api/v1/seals/approvals/"+created.ID+"/cosign", `{"actor":"alice@acme.io","reason":"self"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("self cosign = %d, want 400", code)
	}

	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	ch, _ := hex.DecodeString(created.ChallengeHex)
	sig := ed25519.Sign(priv, ch)
	cosignBody, _ := json.Marshal(map[string]string{
		"actor":          "bob@acme.io",
		"reason":         "independent crypto review",
		"signature_alg":  "ed25519",
		"public_key_hex": hex.EncodeToString(pub),
		"signature_hex":  hex.EncodeToString(sig),
	})
	code, _, raw = do(http.MethodPost, "/api/v1/seals/approvals/"+created.ID+"/cosign", string(cosignBody))
	if code != http.StatusOK || !strings.Contains(string(raw), `"verified_crypto":true`) {
		t.Fatalf("ed25519 cosign = %d %s", code, string(raw))
	}

	// 4. Compliance posture & signed Markdown export
	code, _, raw = do(http.MethodGet, "/api/v1/compliance/posture", "")
	if code != http.StatusOK || !strings.Contains(string(raw), "EU AI Act") || !strings.Contains(string(raw), "EU NIS2") {
		t.Fatalf("compliance posture = %d %s", code, string(raw))
	}
	code, hdr, raw := do(http.MethodGet, "/api/v1/compliance/export?framework=eu-ai-act&format=markdown", "")
	if code != http.StatusOK || !strings.Contains(string(raw), "Art. 14") || !strings.HasPrefix(hdr.Get("X-Ometsuke-Signature"), "ed25519:") {
		t.Fatalf("compliance export = %d sig=%q", code, hdr.Get("X-Ometsuke-Signature"))
	}

	// 5. GitOps bundle & signed WORM archive
	code, _, raw = do(http.MethodGet, "/api/v1/gitops/export?pack=ai-agent-runtime-guard&cluster=prod-eu", "")
	if code != http.StatusOK || !strings.Contains(string(raw), `"policy_count":8`) || !strings.Contains(string(raw), "argocd-application.yaml") {
		t.Fatalf("gitops export = %d %s", code, string(raw))
	}
	code, hdr, _ = do(http.MethodGet, "/api/v1/audit/worm-archive", "")
	if code != http.StatusOK || !strings.HasPrefix(hdr.Get("X-Ometsuke-Signature"), "ed25519:") {
		t.Fatalf("worm archive = %d sig=%q", code, hdr.Get("X-Ometsuke-Signature"))
	}
}
