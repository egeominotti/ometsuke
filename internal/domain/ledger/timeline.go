package ledger

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// MitreMatch classifies one ledger observation onto a MITRE ATT&CK tactic and technique.
type MitreMatch struct {
	TechniqueID string
	Technique   string
	Tactic      string
	Severity    string
	Summary     string
}

// TimelineEvent is one correlated security event inside an incident story.
type TimelineEvent struct {
	EntryID     string
	At          time.Time
	Binary      string
	Hook        string
	Policy      string
	Target      string
	TechniqueID string
	Technique   string
	Tactic      string
	Summary     string
}

// IncidentStory aggregates correlated security observations for one container or host.
type IncidentStory struct {
	ID             string
	Scope          string
	ScopeKind      string
	Node           string
	ContainerID    string
	Severity       string
	FirstAt        time.Time
	LastAt         time.Time
	Tactics        []string
	Techniques     []string
	Events         []TimelineEvent
	MarkdownReport string
}

// BuildIncidentTimelines correlates ledger entries into MITRE ATT&CK kill-chain stories.
func BuildIncidentTimelines(entries []Entry, containerNames map[ContainerID]string) []IncidentStory {
	type bucket struct {
		scope, kind, node string
		container         ContainerID
		events            []TimelineEvent
		seenKey           map[string]struct{}
		tactics           []string
		techniques        []string
		maxSev            int
	}
	byScope := make(map[string]*bucket)
	ordered := slices.Clone(entries)
	slices.SortFunc(ordered, func(a, b Entry) int { return a.At.Compare(b.At) })

	for _, e := range ordered {
		m, ok := ClassifyMitre(e)
		if !ok {
			continue
		}
		key := "host:" + e.Node
		scope := e.Node
		kind := "host"
		if e.Process.Container != "" {
			key = "container:" + string(e.Process.Container)
			kind = "container"
			scope = string(e.Process.Container)
			if name := containerNames[e.Process.Container]; name != "" {
				scope = name
			} else if len(scope) > 12 {
				scope = scope[:12]
			}
		}
		b, exists := byScope[key]
		if !exists {
			b = &bucket{scope: scope, kind: kind, node: e.Node, container: e.Process.Container, seenKey: make(map[string]struct{})}
			byScope[key] = b
		}
		target := firstArg(e.Args)
		dedup := m.TechniqueID + "|" + e.Process.Binary + "|" + e.Hook + "|" + target
		if _, dup := b.seenKey[dedup]; dup && len(b.events) >= 24 {
			continue
		}
		b.seenKey[dedup] = struct{}{}
		b.events = append(b.events, TimelineEvent{
			EntryID:     string(e.ID),
			At:          e.At,
			Binary:      e.Process.Binary,
			Hook:        e.Hook,
			Policy:      e.Policy,
			Target:      target,
			TechniqueID: m.TechniqueID,
			Technique:   m.Technique,
			Tactic:      m.Tactic,
			Summary:     m.Summary,
		})
		if !slices.Contains(b.tactics, m.Tactic) {
			b.tactics = append(b.tactics, m.Tactic)
		}
		if !slices.Contains(b.techniques, m.TechniqueID) {
			b.techniques = append(b.techniques, m.TechniqueID)
		}
		if rank := sevRank(m.Severity); rank > b.maxSev {
			b.maxSev = rank
		}
	}

	stories := make([]IncidentStory, 0, len(byScope))
	for id, b := range byScope {
		if len(b.events) == 0 {
			continue
		}
		sev := storySeverity(b.maxSev, len(b.tactics))
		st := IncidentStory{
			ID:          id,
			Scope:       b.scope,
			ScopeKind:   b.kind,
			Node:        b.node,
			ContainerID: string(b.container),
			Severity:    sev,
			FirstAt:     b.events[0].At,
			LastAt:      b.events[len(b.events)-1].At,
			Tactics:     b.tactics,
			Techniques:  b.techniques,
			Events:      b.events,
		}
		st.MarkdownReport = formatStoryMarkdown(st)
		stories = append(stories, st)
	}
	slices.SortFunc(stories, func(a, b IncidentStory) int {
		if d := sevRank(b.Severity) - sevRank(a.Severity); d != 0 {
			return d
		}
		if d := len(b.Tactics) - len(a.Tactics); d != 0 {
			return d
		}
		return b.LastAt.Compare(a.LastAt)
	})
	return stories
}

// ClassifyMitre maps a single ledger entry to a MITRE ATT&CK technique when security-relevant.
func ClassifyMitre(e Entry) (MitreMatch, bool) {
	hook := strings.ToLower(e.Hook)
	pol := strings.ToLower(e.Policy)
	bin := e.Process.Binary
	arg0 := firstArg(e.Args)
	joined := strings.ToLower(pol + " " + hook + " " + arg0)

	switch {
	case strings.Contains(hook, "memfd_create") || strings.Contains(pol, "fileless-memfd"):
		return MitreMatch{"T1620", "Reflective / Fileless Code Loading", "Defense Evasion", "high", "Created anonymous memfd descriptor for in-memory staging"}, true
	case strings.Contains(hook, "io_uring") || strings.Contains(pol, "io-uring"):
		return MitreMatch{"T1014", "Rootkit / io_uring Syscall Evasion", "Defense Evasion", "high", "Initialized io_uring submission queue"}, true
	case strings.Contains(hook, "sys_bpf") || strings.Contains(pol, "bpf-"):
		return MitreMatch{"T1014", "Kernel eBPF Program Manipulation", "Defense Evasion", "high", "Invoked sys_bpf kernel program operation"}, true
	case strings.Contains(hook, "init_module") || strings.Contains(hook, "delete_module") || strings.Contains(pol, "kernel-module"):
		return MitreMatch{"T1547.006", "Kernel Modules and Extensions", "Persistence", "critical", "Invoked kernel module load or unload syscall"}, true
	case strings.Contains(hook, "kexec") || strings.Contains(pol, "kexec"):
		return MitreMatch{"T1542", "Pre-OS Boot / Live kexec Replacement", "Defense Evasion", "critical", "Attempted live kernel image load via kexec"}, true
	case strings.Contains(pol, "ld-preload") || strings.Contains(joined, "/etc/ld.so.preload"):
		return MitreMatch{"T1574.006", "Dynamic Linker Hijacking (LD_PRELOAD)", "Persistence", "critical", "Modified dynamic linker preload configuration"}, true
	case strings.Contains(pol, "cloud-metadata") || strings.Contains(joined, "169.254.169.254"):
		return MitreMatch{"T1552.005", "Cloud Instance Metadata API (IMDS)", "Credential Access", "critical", "Contacted cloud metadata endpoint for instance credentials"}, true
	case strings.Contains(pol, "credential-theft") || strings.Contains(joined, "/etc/shadow") || strings.Contains(joined, "/etc/gshadow"):
		return MitreMatch{"T1003.008", "OS Credential Dumping (/etc/shadow)", "Credential Access", "high", "Opened protected system password database"}, true
	case strings.Contains(pol, "cloud-credentials") || strings.Contains(joined, ".aws/credentials") || strings.Contains(joined, ".kube/config"):
		return MitreMatch{"T1552.001", "Credentials In Files (Cloud / CLI)", "Credential Access", "high", "Read cloud or orchestrator credential file"}, true
	case strings.Contains(pol, "ssh-private") || strings.Contains(joined, "id_rsa") || strings.Contains(joined, "id_ed25519"):
		return MitreMatch{"T1552.004", "Private Keys (SSH)", "Credential Access", "high", "Read SSH private key material"}, true
	case strings.Contains(pol, "container-escape") || strings.Contains(pol, "namespace-escape") || strings.Contains(joined, "docker.sock") || strings.Contains(joined, "core_pattern"):
		return MitreMatch{"T1611", "Escape to Host", "Privilege Escalation", "critical", "Accessed container escape vector or namespace syscall"}, true
	case strings.Contains(pol, "sysctl") || strings.Contains(joined, "/proc/sys/kernel") || strings.Contains(pol, "lsm-securityfs"):
		return MitreMatch{"T1562.001", "Impair Defenses (Kernel Hardening)", "Defense Evasion", "high", "Modified runtime kernel hardening or LSM control"}, true
	case strings.Contains(pol, "kallsyms") || strings.Contains(joined, "/proc/kallsyms") || strings.Contains(joined, "/dev/mem"):
		return MitreMatch{"T1082", "System Information Discovery (KASLR / Kernel Memory)", "Discovery", "medium", "Read kernel symbol table or raw memory interface"}, true
	case strings.Contains(hook, "ptrace") || strings.Contains(pol, "proc-memory") || strings.Contains(hook, "process_vm"):
		return MitreMatch{"T1055.008", "Process Injection (Ptrace / Memory)", "Privilege Escalation", "high", "Attempted cross-process ptrace or memory access"}, true
	case strings.Contains(hook, "keyctl") || strings.Contains(pol, "keyctl"):
		return MitreMatch{"T1555", "Credentials from Kernel Keyring", "Credential Access", "medium", "Invoked kernel keyring manipulation syscall"}, true
	case strings.Contains(pol, "crypto-miner"):
		return MitreMatch{"T1496", "Resource Hijacking (Crypto-Mining)", "Impact", "high", "Connected to cryptocurrency Stratum mining port"}, true
	case strings.Contains(pol, "lateral-ssh"):
		return MitreMatch{"T1021.004", "Remote Services: SSH Lateral Movement", "Lateral Movement", "medium", "Opened outbound SSH connection from workload"}, true
	case strings.Contains(pol, "log-tampering") || strings.Contains(pol, "log-unlink"):
		return MitreMatch{"T1070.002", "Clear Linux or Mac System Logs", "Defense Evasion", "high", "Modified or deleted system or audit logs"}, true
	case strings.Contains(pol, "reverse-shell") || strings.Contains(pol, "anomalous-egress") || (hook == "tcp_connect" && isWritableBinary(bin)):
		return MitreMatch{"T1059.004", "Unix Shell / Command-and-Control Egress", "Command and Control", "high", "Opened outbound TCP connection from shell or temporary binary"}, true
	case e.Kind == KindExec && isWritableBinary(bin):
		return MitreMatch{"T1105", "Ingress Tool Transfer (Writable Path Exec)", "Execution", "medium", "Executed binary placed in world-writable directory"}, true
	case strings.Contains(pol, "systemd-persistence") || strings.Contains(pol, "pers-"):
		return MitreMatch{"T1543.002", "Systemd / Host Persistence", "Persistence", "high", "Modified host startup, cron, or SSH persistence configuration"}, true
	default:
		return MitreMatch{}, false
	}
}

func isWritableBinary(bin string) bool {
	return strings.HasPrefix(bin, "/tmp/") || strings.HasPrefix(bin, "/var/tmp/") || strings.HasPrefix(bin, "/dev/shm/")
}

func firstArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func sevRank(sev string) int {
	switch sev {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	default:
		return 1
	}
}

func storySeverity(maxSev, tacticCount int) string {
	if maxSev >= 4 || tacticCount >= 3 {
		return "critical"
	}
	if maxSev >= 3 || tacticCount >= 2 {
		return "high"
	}
	return "medium"
}

func formatStoryMarkdown(st IncidentStory) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Ometsuke Incident Timeline: %s (%s)\n\n", st.Scope, st.ScopeKind)
	fmt.Fprintf(&b, "- **Severity:** %s\n", strings.ToUpper(st.Severity))
	fmt.Fprintf(&b, "- **Host node:** `%s`\n", st.Node)
	if st.ContainerID != "" {
		fmt.Fprintf(&b, "- **Container ID:** `%s`\n", st.ContainerID)
	}
	fmt.Fprintf(&b, "- **Window (UTC):** %s to %s\n", st.FirstAt.UTC().Format(time.RFC3339), st.LastAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- **MITRE ATT&CK Tactics (%d):** %s\n", len(st.Tactics), strings.Join(st.Tactics, ", "))
	fmt.Fprintf(&b, "- **MITRE ATT&CK Techniques (%d):** %s\n\n", len(st.Techniques), strings.Join(st.Techniques, ", "))
	b.WriteString("## Chronological Kill Chain\n\n")
	for i, ev := range st.Events {
		fmt.Fprintf(&b, "%d. `%s` **[%s · %s]** — %s (`%s`, hook `%s`)\n",
			i+1, ev.At.UTC().Format("15:04:05.000Z"), ev.TechniqueID, ev.Tactic, ev.Summary, ev.Binary, ev.Hook)
	}
	return b.String()
}
