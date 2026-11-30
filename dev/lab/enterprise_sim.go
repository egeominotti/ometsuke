package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/aiagent"
	"github.com/egeominotti/ometsuke/internal/domain/compliance"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/gitops"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

func simulateAll(ctx context.Context) error {
	tok, err := waitForOperatorToken(ctx)
	if err != nil {
		return err
	}

	fmt.Println("1/10 Alert delivery smoke (webhook + email + telegram)...")
	if err := smoke(ctx); err != nil {
		return err
	}

	fmt.Println("2/10 Post-Quantum 3-node fleet + outbound Reverse Live RPC...")
	if err := waitForSimNodes(ctx); err != nil {
		return err
	}
	var kl map[string]any
	if err := exchange(ctx, "GET", localAPI+"/api/v1/kernel/live?node=dev-ai-gpu-01", nil, &kl, ""); err != nil {
		return fmt.Errorf("remote PQ RPC kernel/live: %w", err)
	}
	var fim map[string]any
	if err := exchange(ctx, "GET", localAPI+"/api/v1/forensics/fim?node=dev-db-prod-02", nil, &fim, ""); err != nil {
		return fmt.Errorf("remote PQ RPC forensics/fim: %w", err)
	}
	fmt.Printf("     ✓ Live PQ Reverse RPC verified on dev-ai-gpu-01 & dev-db-prod-02\n")

	fmt.Println("3/10 AI-Agent Ring 0 Guard discovery...")
	var aiRep aiagent.Report
	if err := exchange(ctx, "GET", localAPI+"/api/v1/ai-agents", nil, &aiRep, ""); err != nil {
		return err
	}
	if aiRep.TotalAgents < 2 || aiRep.HighRiskAgents < 1 {
		return fmt.Errorf("expected >=2 AI agents (>=1 high risk), got %+v", aiRep)
	}
	fmt.Printf("     ✓ Detected %d AI runtimes (%d high-risk: %s score=%d)\n",
		aiRep.TotalAgents, aiRep.HighRiskAgents, aiRep.Agents[0].Runtime, aiRep.Agents[0].RiskScore)

	fmt.Println("4/10 Cross-Node Lateral Movement correlation...")
	var lat domainfleet.LateralReport
	if err := exchange(ctx, "GET", localAPI+"/api/v1/nodes/lateral-movement", nil, &lat, ""); err != nil {
		return err
	}
	if lat.EdgeCount < 1 {
		return fmt.Errorf("expected >=1 lateral movement edge, got %+v", lat)
	}
	fmt.Printf("     ✓ Correlated %s -> %s (%s, confidence=%d%%)\n",
		lat.Edges[0].SourceNode, lat.Edges[0].TargetNode, lat.Edges[0].MITRE, lat.Edges[0].Confidence)

	fmt.Println("5/10 Fleet Canary Policy Rollout (monitor-only + enforce refusal)...")
	if err := exchange(ctx, "POST", localAPI+"/api/v1/nodes/policy-rollout", map[string]any{
		"cluster": "prod-ai", "mode": "enforce", "pack_id": "ai-agent-runtime-guard", "reason": "must fail",
	}, nil, tok); err == nil {
		return fmt.Errorf("expected 403 when attempting enforce rollout")
	}
	var roll map[string]any
	if err := exchange(ctx, "POST", localAPI+"/api/v1/nodes/policy-rollout", map[string]any{
		"cluster": "prod-ai", "mode": "monitor", "canary_percent": 100, "pack_id": "ai-agent-runtime-guard", "reason": "dev compose canary",
	}, &roll, tok); err != nil {
		return fmt.Errorf("monitor rollout failed: %w", err)
	}
	fmt.Printf("     ✓ Enforce blocked (403); staged monitor rollout: assignments=%v\n", roll["assignments"])

	fmt.Println("6/10 Four-Eyes Cryptographic Seal (self-cosign block + Ed25519 cosign)...")
	var created seal.Approval
	if err := exchange(ctx, "POST", localAPI+"/api/v1/seals/approvals", map[string]any{
		"kind": "policy-enforce", "subject": "ometsuke-ai-agent-credential-read",
		"node_id": "dev-ai-gpu-01", "reason": "dev simulation", "actor": "alice@acme.io",
	}, &created, tok); err != nil {
		return err
	}
	if err := exchange(ctx, "POST", localAPI+"/api/v1/seals/approvals/"+created.ID+"/cosign", map[string]any{
		"actor": "alice@acme.io", "reason": "self-cosign must fail",
	}, nil, tok); err == nil {
		return fmt.Errorf("expected self-cosign to fail")
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	challenge, _ := hex.DecodeString(created.ChallengeHex)
	sig := ed25519.Sign(priv, challenge)
	var sealed seal.Approval
	if err := exchange(ctx, "POST", localAPI+"/api/v1/seals/approvals/"+created.ID+"/cosign", map[string]any{
		"actor": "bob@acme.io", "reason": "verified second operator",
		"signature_alg": "ed25519", "public_key_hex": hex.EncodeToString(pub), "signature_hex": hex.EncodeToString(sig),
	}, &sealed, tok); err != nil {
		return err
	}
	if !sealed.VerifiedCrypto || sealed.Status != seal.StatusSealed {
		return fmt.Errorf("expected crypto-verified sealed approval, got %+v", sealed)
	}
	fmt.Printf("     ✓ Four-Eyes seal %s verified with Ed25519 (alice@acme.io + bob@acme.io)\n", sealed.ID)

	fmt.Println("7/10 Compliance Evidence (NIS2, DORA, EU AI Act, SOC 2, ISO 27001)...")
	var comp compliance.PostureReport
	if err := exchange(ctx, "GET", localAPI+"/api/v1/compliance/posture", nil, &comp, ""); err != nil {
		return err
	}
	if len(comp.Frameworks) != 5 {
		return fmt.Errorf("expected 5 compliance frameworks, got %d", len(comp.Frameworks))
	}
	fmt.Printf("     ✓ Compliance overall readiness: %d/100 across 5 frameworks\n", comp.OverallScore)

	fmt.Println("8/10 GitOps bundle (ArgoCD/Flux/Kustomize) & WORM .tar.gz archive...")
	var bundle gitops.Bundle
	if err := exchange(ctx, "GET", localAPI+"/api/v1/gitops/export?pack=ai-agent-runtime-guard&cluster=prod-ai", nil, &bundle, ""); err != nil {
		return err
	}
	if bundle.PolicyCount != 8 {
		return fmt.Errorf("expected 8 AI-Agent policies in GitOps bundle, got %d", bundle.PolicyCount)
	}
	if err := verifyWORMArchive(ctx); err != nil {
		return err
	}
	fmt.Printf("     ✓ GitOps bundle (%d files) + WORM archive (.tar.gz) verified\n", len(bundle.Files))

	fmt.Println("9/10 All 28 MCP tools live verification over /mcp...")
	if err := verifyMCPToolsLive(ctx); err != nil {
		return err
	}

	fmt.Println("10/10 S3 Object Lock COMPLIANCE WORM push, Blast Radius & HA hot snapshot...")
	if err := verifyWORMPushBlastAndSnapshot(ctx, tok); err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, "ALL 10 ENTERPRISE SIMULATIONS PASSED IN DOCKER COMPOSE DEV.")
	return nil
}

func verifyWORMPushBlastAndSnapshot(ctx context.Context, tok string) error {
	var pushRes map[string]any
	if err := exchange(ctx, "POST", localAPI+"/api/v1/audit/worm-push", map[string]any{}, &pushRes, tok); err != nil {
		return fmt.Errorf("worm-push failed: %w", err)
	}
	if pushRes["lock_mode"] != "COMPLIANCE" || pushRes["etag"] == "" {
		return fmt.Errorf("unexpected worm-push receipt: %+v", pushRes)
	}
	var blast map[string]any
	if err := exchange(ctx, "GET", localAPI+"/api/v1/policies/ometsuke-ai-agent-credential-read/blast-radius?hours=168", nil, &blast, ""); err != nil {
		return fmt.Errorf("blast-radius failed: %w", err)
	}
	if blast["risk_level"] == nil {
		return fmt.Errorf("missing risk_level in blast radius: %+v", blast)
	}
	// Unauthenticated loopback request to /admin/ledger-snapshot MUST be refused 403!
	noTokReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, localAPI+"/api/v1/admin/ledger-snapshot", nil)
	noTokResp, err := labHTTP.Do(noTokReq)
	if err != nil {
		return err
	}
	noTokResp.Body.Close()
	if noTokResp.StatusCode != http.StatusForbidden {
		return fmt.Errorf("expected 403 for unauthenticated loopback ledger-snapshot, got %d", noTokResp.StatusCode)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, localAPI+"/api/v1/admin/ledger-snapshot", nil)
	req.Header.Set("Ometsuke-Token", tok)
	resp, err := labHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	snapBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if resp.StatusCode != http.StatusOK || !bytes.HasPrefix(snapBytes, []byte("SQLite format 3\x00")) || resp.Header.Get("X-Ometsuke-Snapshot-SHA256") == "" {
		return fmt.Errorf("hot ledger snapshot invalid: status=%d bytes=%d", resp.StatusCode, len(snapBytes))
	}
	fmt.Printf("     ✓ S3 Object Lock WORM pushed (%v), Blast Radius (%v), HA SQLite snapshot (%d bytes)\n",
		pushRes["object_key"], blast["risk_level"], len(snapBytes))
	return nil
}

func waitForSimNodes(ctx context.Context) error {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		var page struct {
			Nodes []domainfleet.Node `json:"nodes"`
		}
		if err := exchange(ctx, "GET", localAPI+"/api/v1/nodes/page?limit=50", nil, &page, ""); err == nil {
			live := 0
			for _, n := range page.Nodes {
				if n.TunnelLive {
					live++
				}
			}
			if live >= 3 {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("timed out waiting for 3 live Post-Quantum fleet nodes")
}

func verifyWORMArchive(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, localAPI+"/api/v1/audit/worm-archive", nil)
	resp, err := labHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("worm-archive returned HTTP %d", resp.StatusCode)
	}
	raw, _ := io.ReadAll(resp.Body)
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	seen := map[string]bool{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		seen[h.Name] = true
	}
	if !seen["worm-manifest.json"] || !seen["chain-proof.json"] || !seen["manifest.sig.json"] {
		return fmt.Errorf("incomplete WORM tar.gz: %+v", seen)
	}
	return nil
}

func verifyMCPToolsLive(ctx context.Context) error {
	callMCP := func(payload string) ([]byte, error) {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, localAPI+"/mcp", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := labHTTP.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("/mcp HTTP %d: %s", resp.StatusCode, string(b))
		}
		return b, nil
	}
	raw, err := callMCP(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
	if err != nil {
		return err
	}
	var listed struct {
		Result struct {
			Tools []struct{ Name string } `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &listed); err != nil {
		return err
	}
	if len(listed.Result.Tools) != 28 {
		return fmt.Errorf("expected 28 MCP tools, got %d", len(listed.Result.Tools))
	}
	for _, tool := range []string{"ai_agents_inspect", "fleet_lateral_movement", "seal_approvals_list", "compliance_posture", "gitops_manifest_preview"} {
		out, err := callMCP(fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":%q,"arguments":{}}}`, tool))
		if err != nil || strings.Contains(string(out), `"isError":true`) {
			return fmt.Errorf("MCP tool %s failed: err=%v body=%s", tool, err, string(out))
		}
	}
	fmt.Printf("     ✓ 28/28 MCP tools registered & all 5 new governance tools verified\n")
	return nil
}
