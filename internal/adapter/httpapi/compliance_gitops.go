package httpapi

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/aiagent"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/compliance"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/gitops"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

func (s *server) buildComplianceReport(ctx context.Context) compliance.PostureReport {
	now := time.Now().UTC()
	host, _ := os.Hostname()
	in := compliance.EvidenceInput{
		HostName:        host,
		AuditChainValid: true,
		DFIRClean:       true,
		ZeroAutoEnforce: true,
		HardeningScore:  75,
	}
	var (
		auditValid     = true
		auditRows      int
		dfirClean      = true
		fourEyesSealed int
		activePolicies int
		hardeningScore = 75
		fleetTotal     int
		fleetPQ        int
		aiAgents       int
		wg             sync.WaitGroup
	)
	if s.enterprise != nil {
		wg.Go(func() {
			if c, err := s.enterprise.VerifyAuditChain(ctx); err == nil {
				auditValid = c.Valid
				auditRows = c.TotalRows
			}
		})
		wg.Go(func() {
			if latest, err := s.enterprise.LatestDFIRSnapshot(ctx); err == nil && latest != nil {
				dfirClean = latest.RiskScore < 50
			}
		})
		if st, ok := s.fourEyesStore(); ok {
			wg.Go(func() {
				if sealed, err := st.ListFourEyesApprovals(ctx, string(seal.StatusSealed), 200); err == nil {
					fourEyesSealed = len(sealed)
				}
			})
		}
	}
	if s.policies != nil {
		wg.Go(func() {
			if view, err := s.policies.View(ctx); err == nil {
				activePolicies = len(view.Rows)
			}
		})
	}
	if s.posture != nil {
		wg.Go(func() {
			if post := s.posture(); post.Score > 0 {
				hardeningScore = post.Score
			}
		})
	}
	if s.fleetSvc != nil {
		wg.Go(func() {
			var tunnels map[domainfleet.NodeID]bool
			if s.fleetBroker != nil {
				tunnels = s.fleetBroker.OnlineTunnels()
			}
			if page, err := s.fleetSvc.QueryNodesPage(ctx, domainfleet.NodeQuery{Limit: 200}, tunnels); err == nil {
				fleetTotal = max(len(page.Nodes), page.Summary.Total)
				for _, n := range page.Nodes {
					if strings.Contains(n.CryptoSuite, "mldsa65") || n.TunnelLive {
						fleetPQ++
					}
				}
			}
		})
	}
	if s.viewer != nil {
		wg.Go(func() {
			if page, err := s.viewer.Entries(ctx, ledger.Query{Limit: 200}); err == nil {
				aiAgents = aiagent.Detect(now, page.Entries).TotalAgents
			}
		})
	}
	wg.Wait()
	in.AuditChainValid = auditValid
	in.AuditRows = auditRows
	in.DFIRClean = dfirClean
	in.FourEyesSealed = fourEyesSealed
	in.ActivePolicies = activePolicies
	in.HardeningScore = hardeningScore
	in.FleetNodesTotal = fleetTotal
	in.FleetNodesPQ = fleetPQ
	in.AIAgentsObserved = aiAgents
	return compliance.Evaluate(now, in)
}

func (s *server) handleCompliancePosture(w http.ResponseWriter, r *http.Request) {
	rep := s.buildComplianceReport(r.Context())
	rep = rep.Filter(r.URL.Query().Get("framework"))
	writeEnterpriseJSON(w, http.StatusOK, rep)
}

func (s *server) handleComplianceExport(w http.ResponseWriter, r *http.Request) {
	rep := s.buildComplianceReport(r.Context()).Filter(r.URL.Query().Get("framework"))
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	var payload []byte
	var contentType, ext string
	if format == "markdown" || format == "md" {
		payload = []byte(compliance.RenderMarkdown(rep))
		contentType = "text/markdown; charset=utf-8"
		ext = "md"
	} else {
		payload, _ = json.MarshalIndent(rep, "", "  ")
		contentType = "application/json"
		ext = "json"
	}
	pubHex, sigHex := s.signArtifact(payload)
	if sigHex != "" {
		w.Header().Set("X-Ometsuke-Signature", "ed25519:"+sigHex)
		w.Header().Set("X-Ometsuke-Public-Key", pubHex)
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="ometsuke-compliance-%s.%s"`, rep.GeneratedAt.Format("20060102-150405"), ext))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func (s *server) handleGitOpsExport(w http.ResponseWriter, r *http.Request) {
	if s.catalog == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Catalog unavailable.")
		return
	}
	packID := strings.TrimSpace(r.URL.Query().Get("pack"))
	if packID == "" {
		packID = "ai-agent-runtime-guard"
	}
	want := make(map[string]bool)
	for _, pk := range s.catalog.Packs() {
		if pk.ID == packID {
			for _, id := range pk.PolicyIDs {
				want[id] = true
			}
		}
	}
	var specs []gitops.PolicySpec
	for _, p := range s.catalog.Policies() {
		if len(want) == 0 || want[p.ID] {
			specs = append(specs, gitops.PolicySpec{ID: p.ID, Name: p.Name, YAML: p.YAML})
			if len(want) == 0 && len(specs) >= 8 {
				break
			}
		}
	}
	bundle, err := gitops.BuildBundle(time.Now().UTC(), gitops.Request{
		Cluster:   r.URL.Query().Get("cluster"),
		Namespace: r.URL.Query().Get("namespace"),
		RepoURL:   r.URL.Query().Get("repo"),
		PackID:    packID,
		Policies:  specs,
	})
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, bundle)
}

func (s *server) buildWORMArchiveBytes(ctx context.Context, now time.Time) (archive []byte, pubHex, sigHex string, err error) {
	var jsonl bytes.Buffer
	recordCount := 0
	if s.audit != nil {
		if err := s.audit.Export(ctx, &jsonl); err != nil {
			return nil, "", "", fmt.Errorf("export audit records: %w", err)
		}
		recordCount = bytes.Count(jsonl.Bytes(), []byte{'\n'})
	}
	chain := audit.ChainReport{Valid: true, HeadHash: audit.GenesisHash}
	if s.enterprise != nil {
		c, err := s.enterprise.VerifyAuditChain(ctx)
		if err != nil {
			return nil, "", "", fmt.Errorf("verify audit chain: %w", err)
		}
		if !c.Valid {
			return nil, "", "", fmt.Errorf("audit chain verification failed: %s", c.Reason)
		}
		chain = c
	}
	chainJSON, err := json.MarshalIndent(chain, "", "  ")
	if err != nil {
		return nil, "", "", fmt.Errorf("marshal chain proof: %w", err)
	}
	manifestJSON, err := json.MarshalIndent(map[string]any{
		"schema":              "ometsuke.worm-audit.v1",
		"generated_at":        now.Format(time.RFC3339),
		"s3_object_lock_mode": "COMPLIANCE",
		"retention_days":      365,
		"record_count":        recordCount,
		"audit_chain_valid":   chain.Valid,
		"audit_head_hash":     chain.HeadHash,
		"files": map[string]string{
			"audit-records.jsonl": sha256Hex(jsonl.Bytes()),
			"chain-proof.json":    sha256Hex(chainJSON),
		},
	}, "", "  ")
	if err != nil {
		return nil, "", "", fmt.Errorf("marshal worm manifest: %w", err)
	}
	pubHex, sigHex = s.signArtifact(manifestJSON)
	sigDoc, err := json.MarshalIndent(map[string]string{
		"algorithm": "ed25519", "public_key": pubHex, "signature": sigHex,
	}, "", "  ")
	if err != nil {
		return nil, "", "", fmt.Errorf("marshal manifest signature: %w", err)
	}
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	entries := [4]struct {
		name string
		data []byte
	}{
		{"audit-records.jsonl", jsonl.Bytes()}, {"chain-proof.json", chainJSON},
		{"worm-manifest.json", manifestJSON}, {"manifest.sig.json", sigDoc},
	}
	for _, f := range entries {
		if err := addTarFile(tw, f.name, f.data, now); err != nil {
			return nil, "", "", fmt.Errorf("write %s: %w", f.name, err)
		}
	}
	if err := tw.Close(); err != nil {
		return nil, "", "", fmt.Errorf("close worm tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		return nil, "", "", fmt.Errorf("close worm gzip: %w", err)
	}
	return out.Bytes(), pubHex, sigHex, nil
}

func (s *server) handleWORMArchive(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	archive, _, sigHex, err := s.buildWORMArchiveBytes(r.Context(), now)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sigHex != "" {
		w.Header().Set("X-Ometsuke-Signature", "ed25519:"+sigHex)
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="ometsuke-worm-audit-%s.tar.gz"`, now.Format("20060102-150405")))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(archive)
}

func (s *server) signArtifact(data []byte) (pubHex, sigHex string) {
	if len(s.signingSeed) != ed25519.SeedSize {
		return "", ""
	}
	priv := ed25519.NewKeyFromSeed(s.signingSeed)
	pub := priv.Public().(ed25519.PublicKey)
	return hex.EncodeToString(pub), hex.EncodeToString(ed25519.Sign(priv, data))
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func addTarFile(tw *tar.Writer, name string, data []byte, mod time.Time) error {
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), ModTime: mod}); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}
