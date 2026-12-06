package mcp

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/domain/aiagent"
	"github.com/egeominotti/ometsuke/internal/domain/compliance"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/gitops"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

type complianceArgs struct {
	Framework string `json:"framework,omitempty" jsonschema:"Optional regulatory framework filter: all, nis2, dora, eu-ai-act, soc2, or iso27001."`
}

type sealListArgs struct {
	Status string `json:"status,omitempty" jsonschema:"Optional Four-Eyes status filter: pending_second_seal, sealed, rejected, or expired."`
}

type gitopsArgs struct {
	Pack      string `json:"pack,omitempty" jsonschema:"Curated starter pack ID (defaults to ai-agent-runtime-guard)."`
	Cluster   string `json:"cluster,omitempty" jsonschema:"Target Kubernetes cluster label (lowercase DNS label)."`
	Namespace string `json:"namespace,omitempty" jsonschema:"Target Tetragon namespace (defaults to tetragon)."`
}

func (t tools) governanceTools() {
	register(t, protocol.AIAgentsInspect, "Inspect running AI coding agents, LLM runtimes, and MCP servers with Ring 0 risk signals and recommended watch policies.", schema[optionalNodeArgs](), func(ctx context.Context, args optionalNodeArgs) (any, error) {
		var entries []ledger.Entry
		if t.Viewer != nil {
			q := ledger.Query{Limit: ledger.MaxLimit, Node: strings.TrimSpace(args.NodeID)}
			if page, err := t.Viewer.Entries(ctx, q); err == nil {
				entries = page.Entries
			}
		}
		return aiagent.Detect(time.Now().UTC(), entries), nil
	})

	register(t, protocol.FleetLateralMovement, "Correlate cross-node lateral movement paths (SSH, TCP, remote exec) across enrolled fleet nodes and recent ledger activity.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		var nodes []domainfleet.Node
		if t.FleetNodes != nil {
			if page, err := t.FleetNodes(ctx, domainfleet.NodeQuery{Limit: 200}); err == nil {
				nodes = page.Nodes
			}
		}
		var entries []ledger.Entry
		if t.Viewer != nil {
			if page, err := t.Viewer.Entries(ctx, ledger.Query{Limit: ledger.MaxLimit}); err == nil {
				entries = page.Entries
			}
		}
		return domainfleet.CorrelateLateralMovement(time.Now().UTC(), nodes, entries, 15*time.Minute), nil
	})

	register(t, protocol.SealApprovalsList, "List Four-Eyes (two-person) cryptographic seal approval requests and their cosign status (read-only; agents can never cosign).", schema[sealListArgs](), func(ctx context.Context, args sealListArgs) (any, error) {
		if t.FourEyesList == nil {
			return map[string]any{"approvals": []seal.Approval{}}, nil
		}
		wantStatus := strings.TrimSpace(args.Status)
		list, err := t.FourEyesList(ctx, wantStatus, 50)
		if err != nil {
			return nil, err
		}
		now := time.Now().UTC()
		out := make([]seal.Approval, 0, len(list))
		for _, a := range list {
			a.Status = a.EffectiveStatus(now)
			if wantStatus != "" && string(a.Status) != wantStatus {
				continue
			}
			out = append(out, a)
		}
		return map[string]any{"approvals": out}, nil
	})

	register(t, protocol.CompliancePosture, "Evaluate live Ometsuke runtime security evidence against EU NIS2, DORA, EU AI Act, SOC 2 Type II, and ISO 27001 controls.", schema[complianceArgs](), func(ctx context.Context, args complianceArgs) (any, error) {
		now := time.Now().UTC()
		host, _ := os.Hostname()
		in := compliance.EvidenceInput{
			HostName:        host,
			AuditChainValid: t.AuditVerify == nil,
			DFIRClean:       true,
			ZeroAutoEnforce: true,
			HardeningScore:  75,
		}
		if t.AuditVerify != nil {
			c, err := t.AuditVerify(ctx)
			if err != nil {
				in.AuditChainValid = false
			} else {
				in.AuditChainValid = c.Valid
				in.AuditRows = c.TotalRows
			}
		}
		if t.LatestSweep != nil {
			latest, err := t.LatestSweep(ctx)
			if err != nil {
				in.DFIRClean = false
			} else if latest != nil {
				in.DFIRClean = latest.RiskScore < 50
			}
		}
		if t.Policies != nil {
			if v, err := t.Policies.View(ctx); err == nil {
				in.ActivePolicies = len(v.Rows)
			}
		}
		if t.Posture != nil {
			if p := t.Posture(); len(p.Checks) > 0 {
				in.HardeningScore = p.Score
			}
		}
		if t.FourEyesList != nil {
			var count int
			if list, err := t.FourEyesList(ctx, string(seal.StatusSealed), 200); err == nil {
				for _, a := range list {
					if a.EffectiveStatus(now) == seal.StatusSealed {
						count++
					}
				}
			}
			if consumed, err := t.FourEyesList(ctx, string(seal.StatusConsumed), 200); err == nil {
				count += len(consumed)
			}
			in.FourEyesSealed = count
		}
		if t.FleetNodes != nil {
			if page, err := t.FleetNodes(ctx, domainfleet.NodeQuery{Limit: 200}); err == nil {
				in.FleetNodesTotal = max(len(page.Nodes), page.Summary.Total)
				pagePQ := 0
				for _, n := range page.Nodes {
					if strings.Contains(n.CryptoSuite, "mldsa65") || n.TunnelLive {
						pagePQ++
					}
				}
				in.FleetNodesPQ = max(pagePQ, page.Summary.PQHybrid)
			}
		}
		if t.Viewer != nil {
			if page, err := t.Viewer.Entries(ctx, ledger.Query{Limit: 200}); err == nil {
				in.AIAgentsObserved = aiagent.Detect(now, page.Entries).TotalAgents
			}
		}
		return compliance.Evaluate(now, in).Filter(args.Framework), nil
	})

	register(t, protocol.GitOpsManifestPreview, "Preview deterministic ArgoCD, Flux, and Kustomize monitor-first TracingPolicy manifests for a curated starter pack (read-only).", schema[gitopsArgs](), func(_ context.Context, args gitopsArgs) (any, error) {
		if t.GitOpsSpecs == nil {
			return nil, missing()
		}
		packID := strings.TrimSpace(args.Pack)
		if packID == "" {
			packID = "ai-agent-runtime-guard"
		}
		specs := t.GitOpsSpecs(packID)
		if len(specs) == 0 {
			return nil, errs.Invalid("Unknown policy pack", fmt.Sprintf("Unknown policy pack %q.", packID))
		}
		return gitops.BuildBundle(time.Now().UTC(), gitops.Request{
			Cluster:   args.Cluster,
			Namespace: args.Namespace,
			PackID:    packID,
			Policies:  specs,
		})
	})
}
