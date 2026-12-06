package httpapi

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/aiagent"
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
		AuditChainValid: s.enterprise == nil,
		DFIRClean:       true,
		ZeroAutoEnforce: true,
		HardeningScore:  75,
	}
	var (
		auditValid     = s.enterprise == nil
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
			c, err := s.enterprise.VerifyAuditChain(ctx)
			if err != nil {
				auditValid = false
				return
			}
			auditValid = c.Valid
			auditRows = c.TotalRows
		})
		wg.Go(func() {
			latest, err := s.enterprise.LatestDFIRSnapshot(ctx)
			if err != nil {
				dfirClean = false
				return
			}
			if latest != nil {
				dfirClean = latest.RiskScore < 50
			}
		})
		if st, ok := s.fourEyesStore(); ok {
			wg.Go(func() {
				var count int
				if sealed, err := st.ListFourEyesApprovals(ctx, string(seal.StatusSealed), 200); err == nil {
					for _, a := range sealed {
						if a.EffectiveStatus(now) == seal.StatusSealed {
							count++
						}
					}
				}
				if consumed, err := st.ListFourEyesApprovals(ctx, string(seal.StatusConsumed), 200); err == nil {
					count += len(consumed)
				}
				fourEyesSealed = count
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
			if post := s.posture(); len(post.Checks) > 0 {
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
				pagePQ := 0
				for _, n := range page.Nodes {
					if strings.Contains(n.CryptoSuite, "mldsa65") || n.TunnelLive {
						pagePQ++
					}
				}
				fleetPQ = max(pagePQ, page.Summary.PQHybrid)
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
	if !s.requireGlobalScope(w, r, "tenant cluster scope forbids inspecting global compliance posture") {
		return
	}
	rep := s.buildComplianceReport(r.Context())
	rep = rep.Filter(r.URL.Query().Get("framework"))
	writeEnterpriseJSON(w, http.StatusOK, rep)
}

func (s *server) handleComplianceExport(w http.ResponseWriter, r *http.Request) {
	if !s.requireGlobalScope(w, r, "tenant cluster scope forbids exporting global compliance evidence") {
		return
	}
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
	foundPack := false
	for _, pk := range s.catalog.Packs() {
		if pk.ID == packID {
			foundPack = true
			for _, id := range pk.PolicyIDs {
				want[id] = true
			}
			break
		}
	}
	if !foundPack {
		writeEnterpriseErr(w, http.StatusBadRequest, fmt.Sprintf("unknown policy pack %q", packID))
		return
	}
	var specs []gitops.PolicySpec
	for _, p := range s.catalog.Policies() {
		if want[p.ID] {
			specs = append(specs, gitops.PolicySpec{ID: p.ID, Name: p.Name, YAML: p.YAML})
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

func (s *server) signArtifact(data []byte) (pubHex, sigHex string) {
	if len(s.signingSeed) != ed25519.SeedSize {
		return "", ""
	}
	priv := ed25519.NewKeyFromSeed(s.signingSeed)
	pub := priv.Public().(ed25519.PublicKey)
	return hex.EncodeToString(pub), hex.EncodeToString(ed25519.Sign(priv, data))
}
