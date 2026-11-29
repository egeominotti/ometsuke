package assist

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

var sectionGuide = map[string]string{
	"alerts":     "Alert records anomalies in the background. Open the linked ledger entries to investigate a finding. Use the operator link to configure email, Telegram or a webhook. Each channel records its own delivery status.",
	"threats":    "Threats lists signals found in local records. Inspect the cited evidence before drawing a conclusion or proposing a monitor-only policy.",
	"overview":   "Overview shows activity across the selected time window. Inspect the event density and open a recent entry to see its recorded details.",
	"events":     "Events lists the ledger. Filter by kind, policy or minimum severity and select a row to inspect its process, operation and reported gaps.",
	"tree":       "Process tree groups related processes. Select a process to inspect it and its ledger entries. A missing parent or incomplete lineage is a gap in the available observations.",
	"graphs":     "Decision graphs shows the installed revision. Select a step to inspect its rule and follow the labeled edges for each possible answer. A judge scores a question against that revision's thresholds. A highlighted case route links to the observed path.",
	"decisions":  "Decisions lists cases for human review. Open a case to inspect its proposed action, route and evidence. A seal records a person's decision and reason in the audit history. The case view explains the proposal's effect.",
	"policies":   "Policies lists saved and observed policies. Open a policy to inspect its status, hooks and mode. An explicit watch suggestion can open a draft for the operator to review.",
	"health":     "Health shows the state of event collection and recorded increases in loss counters. Compare the stage and time of a loss before drawing conclusions from missing events.",
	"audit":      "Audit log lists operator decisions and machine actions newest first. Open the export to obtain the complete append-only history as JSON lines.",
	"settings":   "Settings shows service connections, access, judgment and budget. Open Model providers to edit the language model, the judge and spending settings.",
	"providers":  "Model providers configures the explanatory language model, judge credentials, active judge and daily budget. Saved changes apply to future calls. Graph revisions pin their judge and version.",
	"onboarding": "First run connects Ometsuke to a running Tetragon agent by its local Unix socket. Replay reads a recording. Health shows the current connection state.",
	"navigation": "Use Overview for trends, Events for individual records, Alert for anomaly notifications, Process tree for ancestry, Kernel live for Ring 0/Ring 3 topology, Memory forensics for per-process VMA/FD/namespace analysis, Incident timeline for MITRE kill chains, Decisions and Decision graphs for routing, Policies, Kernel hardening, Firewall and Firewall live for controls, Audit log and DFIR sweep for records and hunting, and Health/Settings for system state.",
}

var observedSections = map[string]bool{"overview": true, "events": true, "tree": true, "policies": true, "graphs": true, "health": true}

type topicGuide struct{ section, text string }

var topicGuides = map[string]topicGuide{
	"autonomy":          {"policies", "Autonomous investigation monitors the operator’s directory and checks evidence for each exact executable. A cited positive assessment opens a proposal. An operator must confirm the exact pathname and reason before the controller can enable socket blocking. An attached rule and an observed block are reported separately."},
	"model-usage":       {"settings", "Model usage groups model and judge calls over a UTC date range. Reported token counts come from the provider. Keep estimated and unknown counts separate. The local price estimate may differ from the provider invoice."},
	"protection":        {"policies", "Protection can monitor one approved policy load in watch mode. A new withheld intervention opens a review. Inspect its evidence in Policies before explicitly approving any change of mode."},
	"case-detail":       {"decisions", "Review the case's evidence and the recorded graph route before approving or rejecting its proposal. The case-specific question panel uses that case's numbered evidence."},
	"policy-detail":     {"policies", "The detail view separates the saved policy text from the status reported by the agent. Inspect the hooks, counters and current mode before considering a change."},
	"policy-load":       {"policies", "Guided setup prepares a policy draft. Review its exact target and validated text, then give a reason and explicitly approve loading it in watch mode."},
	"policy-enforce":    {"policies", "The enforcement dialog shows the policy's evidence and eligibility. Changing to enforce mode requires a person's explicit approval and recorded reason."},
	"policy-watch":      {"policies", "The watch-mode dialog describes the change. Review it, give a reason and confirm watch mode to record the change in the audit log."},
	"install":           {"onboarding", "Use the installation help to check host prerequisites, install or start Tetragon, then return to the connection form and connect to the local socket."},
	"provider-setup":    {"providers", "Choose the provider protocol, model, endpoint and response format accepted by your service. Keep, replace or clear credentials in the local form, set the daily budget and save."},
	"kernel-live":       {"tree", "Kernel live maps Ring 0 kernel threads, Ring 3 user processes, loaded kernel modules and live Tetragon eBPF bridges. Click any process or hook to inspect parent-child lineage or jump to Memory forensics."},
	"firewall-live":     {"policies", "Firewall live visualizes workloads, eBPF cgroup firewall verdicts, outbound destinations by risk class (cloud IMDS, C2/Stratum, SSH lateral, external, loopback) and live host listening sockets. Configure workload allowlists in Firewall before enabling enforcement."},
	"memory-forensics":  {"tree", "Memory forensics inspects read-only /proc/<pid>/{maps,smaps_rollup,status,fd,ns} metadata without reading process memory contents. Prioritize CRITICAL/HIGH findings such as RWX pages, fileless memfd mappings, deleted executables and host-shared container namespaces."},
	"dfir-sweep":        {"audit", "DFIR sweep performs a read-only host threat hunt covering Linux kernel taint flags, hidden-PID cross-view checks, persistence vectors (ld.so.preload, cron, systemd, SSH metadata), SUID/GTFOBins binaries and custom IOC scans, sealing reports with SHA-256 chain-of-custody."},
	"kernel-hardening":  {"policies", "Kernel hardening evaluates live CIS/KSPP sysctl and LSM posture alongside 24 monitor-first kernel hardening TracingPolicies. Load controls in watch mode first and verify them before any enforcement decision."},
	"incident-timeline": {"threats", "Incident timeline correlates related container and host detections into MITRE ATT&CK kill-chain stories ordered chronologically. Export JSON or Markdown timelines for incident response handoff."},
}

func (q Request) checkContext() error {
	if _, ok := sectionGuide[q.Section]; !ok {
		return errs.Invalid("Unknown assistant section", "Choose a section of the console.")
	}
	if q.Topic != "" {
		topic, ok := topicGuides[q.Topic]
		if !ok || topic.section != q.Section && !(q.Topic == "provider-setup" && q.Section == "settings") {
			return errs.Invalid("Invalid assistant topic", "Choose a topic in the current section.")
		}
	}
	if q.DraftPolicy && q.Section != "policies" || q.Entry != "" && q.Section != "events" && q.Section != "tree" ||
		q.PolicyName != "" && (q.Section != "policies" || !policy.LookupName(q.PolicyName)) ||
		(q.GraphName != "" || q.GraphStep != "") && q.Section != "graphs" {
		return errs.Invalid("Invalid section context", "Choose a selection from the current section.")
	}
	if (q.UsageFrom != "" || q.UsageTo != "") && q.Topic != "model-usage" {
		return errs.Invalid("Invalid usage range", "Select a UTC period in Model usage.")
	}
	if q.SignalID != "" && (q.Section != "threats" && !(q.Section == "policies" && q.DraftPolicy) || len(q.SignalID) > 80 || strings.ContainsFunc(q.SignalID, func(r rune) bool { return unicode.IsSpace(r) || !unicode.IsPrint(r) })) {
		return errs.Invalid("Invalid signal selection", "Choose a signal in Threats or its watch policy draft.")
	}
	if q.AlertID != "" && (q.Section != "alerts" || !validAlertID(q.AlertID)) {
		return errs.Invalid("Invalid alert selection", "Choose an alert from the local list.")
	}
	if q.CaseID != "" {
		id, err := strconv.Atoi(q.CaseID)
		if q.Section != "decisions" || err != nil || id < 1 || words.CaseID(id) != q.CaseID {
			return errs.Invalid("Invalid case selection", "Use the case number displayed in Decisions.")
		}
	}
	return nil
}

// Selection identifiers are local lookup keys. A repeated key in the
// operator's question should also stay out of the outbound brief.
func (q *Request) aliasSelection() {
	q.aliasValues([]questionAlias{
		{q.AlertID, "the selected alert"}, {q.SignalID, "the selected signal"}, {q.PolicyName, "the selected policy"}, {q.CaseID, "the selected case"},
		{string(q.Entry), "the selected entry"}, {q.GraphName, "the selected graph"}, {q.GraphStep, "the selected step"},
	})
}

type questionAlias struct{ value, alias string }

func (q *Request) aliasValues(values []questionAlias) {
	aliases := map[string]string{}
	var patterns []string
	lower := strings.ToLower(q.Question)
	for _, item := range values {
		if !strings.Contains(lower, strings.ToLower(item.value)) {
			continue
		}
		if item.value == "" || len(item.value) > len(q.Question) || !utf8.ValidString(item.value) {
			continue
		}
		aliases[strings.ToLower(item.value)] = item.alias
		patterns = append(patterns, regexp.QuoteMeta(item.value))
	}
	if len(patterns) == 0 {
		return
	}
	// Replace longest matches in one pass so an overlapping graph name cannot
	// expose the remainder of its step ID or modify a replacement just made.
	keys := regexp.MustCompile("(?i)(?:" + strings.Join(patterns, "|") + ")")
	keys.Longest()
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }
	var out strings.Builder
	last := 0
	for _, pos := range keys.FindAllStringIndex(q.Question, -1) {
		before, _ := utf8.DecodeLastRuneInString(q.Question[:pos[0]])
		after, _ := utf8.DecodeRuneInString(q.Question[pos[1]:])
		if word(before) || word(after) {
			continue
		}
		alias, ok := aliases[strings.ToLower(q.Question[pos[0]:pos[1]])]
		if !ok {
			continue
		}
		out.WriteString(q.Question[last:pos[0]])
		out.WriteString(alias)
		last = pos[1]
	}
	out.WriteString(q.Question[last:])
	q.Question = out.String()
}
