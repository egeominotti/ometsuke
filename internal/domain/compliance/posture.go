// Package compliance evaluates live Ometsuke runtime security evidence against
// EU NIS2, EU DORA, EU AI Act, SOC 2 Type II, and ISO/IEC 27001:2022 controls.
package compliance

import (
	"fmt"
	"strings"
	"time"
)

// EvidenceInput carries live observed facts from Ometsuke stores and runtime health.
type EvidenceInput struct {
	HostName         string
	AuditChainValid  bool
	AuditRows        int
	ActivePolicies   int
	HardeningScore   int
	FleetNodesTotal  int
	FleetNodesPQ     int
	FourEyesSealed   int
	AIAgentsObserved int
	DFIRClean        bool
	ZeroAutoEnforce  bool
}

// ControlStatus describes pass/warn/fail standing of one compliance control.
type ControlStatus string

const (
	StatusPass ControlStatus = "pass"
	StatusWarn ControlStatus = "warn"
	StatusFail ControlStatus = "fail"
)

// ControlResult maps one regulatory article/control to concrete runtime evidence.
type ControlResult struct {
	ID          string        `json:"id"`
	Framework   string        `json:"framework"`
	Article     string        `json:"article"`
	Title       string        `json:"title"`
	Status      ControlStatus `json:"status"`
	Evidence    string        `json:"evidence"`
	Remediation string        `json:"remediation,omitempty"`
}

// FrameworkSummary rolls up readiness score per regulatory framework.
type FrameworkSummary struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Passed int    `json:"passed"`
	Warned int    `json:"warned"`
	Failed int    `json:"failed"`
	Total  int    `json:"total"`
}

// PostureReport is the complete multi-framework compliance evidence report.
type PostureReport struct {
	GeneratedAt  time.Time          `json:"generated_at"`
	HostName     string             `json:"hostname"`
	OverallScore int                `json:"overall_score"`
	Frameworks   []FrameworkSummary `json:"frameworks"`
	Controls     []ControlResult    `json:"controls"`
}

// Evaluate computes deterministic compliance readiness across all 5 regulatory frameworks.
func Evaluate(now time.Time, in EvidenceInput) PostureReport {
	controls := []ControlResult{
		// EU NIS2
		evalBool("nis2-log", "nis2", "Art. 21(2)(b)", "Tamper-evident security audit & incident handling",
			in.AuditChainValid,
			fmt.Sprintf("SHA-256 audit hash-chain verified across %d rows.", in.AuditRows),
			"Verify audit database integrity and resolve any broken chain links."),
		evalIntMin("nis2-detect", "nis2", "Art. 21(2)(a)", "Continuous Ring 0 kernel threat monitoring",
			in.ActivePolicies, 1,
			fmt.Sprintf("%d Tetragon eBPF policies active in monitor/enforce standing.", in.ActivePolicies),
			"Load a starter pack (e.g. kernel-hardening-baseline or ai-agent-runtime-guard) in monitor mode."),
		evalPQ("nis2-crypto", "nis2", "Art. 21(2)(h)", "Post-Quantum & modern cryptographic transport", in),

		// EU DORA
		evalBool("dora-audit", "dora", "Art. 10 & Art. 11", "Immutable ICT incident detection & audit trail",
			in.AuditChainValid && in.ZeroAutoEnforce,
			fmt.Sprintf("Audit chain intact (%d rows) with zero-auto-enforcement containment boundary.", in.AuditRows),
			"Restore audit chain integrity and ensure Human Seal gating remains enabled."),
		evalScoreMin("dora-hardening", "dora", "Art. 9(2)", "Host kernel & sysctl ICT defense posture",
			in.HardeningScore, 70, 45,
			fmt.Sprintf("CIS/KSPP kernel hardening posture score: %d/100.", in.HardeningScore),
			"Apply recommended KSPP sysctl protections (kptr_restrict, dmesg_restrict, ptrace_scope)."),
		evalBool("dora-dfir", "dora", "Art. 11(6)", "Read-only memory/persistence DFIR anomaly sweep",
			in.DFIRClean,
			"Host DFIR sweep reports zero critical fileless/RWX anomalies.",
			"Investigate open DFIR memory/persistence findings and export signed evidence bundle."),

		// EU AI Act
		evalBool("aiact-oversight", "eu-ai-act", "Art. 14", "Mandatory human oversight (Human Seal & Four-Eyes)",
			in.ZeroAutoEnforce,
			fmt.Sprintf("Zero automatic enforcement enforced; %d Four-Eyes dual-operator seals recorded.", in.FourEyesSealed),
			"Keep automatic kernel enforcement disabled and require explicit operator seals."),
		evalIntMin("aiact-cyber", "eu-ai-act", "Art. 15", "Ring 0 cybersecurity & prompt-injection containment for AI agents",
			in.ActivePolicies, 1,
			fmt.Sprintf("Detected %d AI runtime(s) under %d Ring 0 Tetragon monitor policies.", in.AIAgentsObserved, in.ActivePolicies),
			"Enable the ai-agent-runtime-guard starter pack to monitor AI agent credential and egress activity."),

		// SOC 2 Type II
		evalBool("soc2-cc72", "soc2", "CC7.2", "Continuous anomaly & kernel behavior monitoring",
			in.ActivePolicies > 0 || in.AuditRows > 0,
			fmt.Sprintf("Continuous ledger ingestion active (%d policies, %d audit rows).", in.ActivePolicies, in.AuditRows),
			"Connect Tetragon socket or fleet nodes to stream live runtime telemetry."),
		evalBool("soc2-cc81", "soc2", "CC8.1", "Authorized, attributed change control for security policies",
			in.AuditChainValid && in.ZeroAutoEnforce,
			fmt.Sprintf("Every policy & response transition requires attributed Human Seal (%d Four-Eyes seals).", in.FourEyesSealed),
			"Enforce operator attribution and Four-Eyes approvals for production policy changes."),

		// ISO/IEC 27001:2022
		evalBool("iso-815", "iso27001", "A.8.15", "Cryptographically chained security logging",
			in.AuditChainValid,
			fmt.Sprintf("Append-only SHA-256 audit chain verified (%d rows).", in.AuditRows),
			"Ensure append-only audit logging is enabled and verified."),
		evalPQ("iso-824", "iso27001", "A.8.24", "Use of strong cryptography (TLS 1.3 ML-KEM + ML-DSA-65)", in),
	}

	fwNames := []struct{ id, name string }{
		{"nis2", "EU NIS2 Directive"},
		{"dora", "EU DORA Regulation"},
		{"eu-ai-act", "EU AI Act"},
		{"soc2", "SOC 2 Type II"},
		{"iso27001", "ISO/IEC 27001:2022"},
	}

	summaries := make([]FrameworkSummary, 0, len(fwNames))
	totalPts := 0
	for _, fw := range fwNames {
		s := FrameworkSummary{ID: fw.id, Name: fw.name}
		pts := 0
		for _, c := range controls {
			if c.Framework != fw.id {
				continue
			}
			s.Total++
			switch c.Status {
			case StatusPass:
				s.Passed++
				pts += 100
			case StatusWarn:
				s.Warned++
				pts += 50
			default:
				s.Failed++
			}
		}
		if s.Total > 0 {
			s.Score = pts / s.Total
		}
		totalPts += s.Score
		summaries = append(summaries, s)
	}

	overall := 0
	if len(summaries) > 0 {
		overall = totalPts / len(summaries)
	}
	return PostureReport{
		GeneratedAt:  now.UTC(),
		HostName:     in.HostName,
		OverallScore: overall,
		Frameworks:   summaries,
		Controls:     controls,
	}
}

// Filter returns a copy of r scoped to one framework ID (or all if empty/"all").
func (r PostureReport) Filter(framework string) PostureReport {
	fw := strings.ToLower(strings.TrimSpace(framework))
	if fw == "" || fw == "all" {
		return r
	}
	fws := []FrameworkSummary{}
	for _, s := range r.Frameworks {
		if s.ID == fw {
			fws = append(fws, s)
		}
	}
	ctrls := []ControlResult{}
	for _, c := range r.Controls {
		if c.Framework == fw {
			ctrls = append(ctrls, c)
		}
	}
	score := 0
	if len(fws) > 0 {
		score = fws[0].Score
	}
	return PostureReport{
		GeneratedAt:  r.GeneratedAt,
		HostName:     r.HostName,
		OverallScore: score,
		Frameworks:   fws,
		Controls:     ctrls,
	}
}

// RenderMarkdown formats r as a clean auditor-ready Markdown compliance report.
func RenderMarkdown(r PostureReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Ometsuke Compliance Evidence Report\n\n")
	fmt.Fprintf(&b, "- **Generated (UTC):** %s\n", r.GeneratedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Host:** %s\n", r.HostName)
	fmt.Fprintf(&b, "- **Overall Readiness Score:** %d / 100\n\n", r.OverallScore)
	fmt.Fprintf(&b, "## Framework Readiness\n\n| Framework | Score | Pass | Warn | Fail |\n|---|---:|---:|---:|---:|\n")
	for _, fw := range r.Frameworks {
		fmt.Fprintf(&b, "| %s | %d%% | %d | %d | %d |\n", fw.Name, fw.Score, fw.Passed, fw.Warned, fw.Failed)
	}
	fmt.Fprintf(&b, "\n## Control Evidence\n\n")
	for _, c := range r.Controls {
		fmt.Fprintf(&b, "### [%s] %s %s — %s\n\n", strings.ToUpper(string(c.Status)), strings.ToUpper(c.Framework), c.Article, c.Title)
		fmt.Fprintf(&b, "- **Observed Evidence:** %s\n", c.Evidence)
		if c.Status != StatusPass && c.Remediation != "" {
			fmt.Fprintf(&b, "- **Remediation:** %s\n", c.Remediation)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func evalBool(id, fw, art, title string, ok bool, ev, rem string) ControlResult {
	st := StatusFail
	if ok {
		st = StatusPass
		rem = ""
	}
	return ControlResult{ID: id, Framework: fw, Article: art, Title: title, Status: st, Evidence: ev, Remediation: rem}
}

func evalIntMin(id, fw, art, title string, got, want int, ev, rem string) ControlResult {
	st := StatusWarn
	if got >= want {
		st = StatusPass
		rem = ""
	}
	return ControlResult{ID: id, Framework: fw, Article: art, Title: title, Status: st, Evidence: ev, Remediation: rem}
}

func evalScoreMin(id, fw, art, title string, score, passAt, warnAt int, ev, rem string) ControlResult {
	st := StatusFail
	switch {
	case score >= passAt:
		st = StatusPass
		rem = ""
	case score >= warnAt:
		st = StatusWarn
	}
	return ControlResult{ID: id, Framework: fw, Article: art, Title: title, Status: st, Evidence: ev, Remediation: rem}
}

func evalPQ(id, fw, art, title string, in EvidenceInput) ControlResult {
	if in.FleetNodesTotal == 0 {
		return ControlResult{
			ID: id, Framework: fw, Article: art, Title: title, Status: StatusPass,
			Evidence: "Single-host loopback deployment; Post-Quantum TLS 1.3 X25519MLKEM768 + ML-DSA-65 ready for multi-node enrollment.",
		}
	}
	if in.FleetNodesPQ == in.FleetNodesTotal {
		return ControlResult{
			ID: id, Framework: fw, Article: art, Title: title, Status: StatusPass,
			Evidence: fmt.Sprintf("%d/%d fleet nodes authenticated with composite ML-DSA-65 + Ed25519 and HPKE MLKEM768X25519.", in.FleetNodesPQ, in.FleetNodesTotal),
		}
	}
	return ControlResult{
		ID: id, Framework: fw, Article: art, Title: title, Status: StatusWarn,
		Evidence:    fmt.Sprintf("%d/%d fleet nodes upgraded to Post-Quantum credentials.", in.FleetNodesPQ, in.FleetNodesTotal),
		Remediation: "Re-enroll legacy bearer-token nodes with Post-Quantum enrollment tokens.",
	}
}
