package forensics

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var taintDefinitions = []TaintFlag{
	{Bit: 0, Letter: "P", Name: "proprietary-module", Description: "Proprietary module loaded", Severity: "low"},
	{Bit: 1, Letter: "F", Name: "forced-module", Description: "Module force-loaded (insmod -f)", Severity: "high"},
	{Bit: 2, Letter: "S", Name: "out-of-spec-cpu", Description: "Kernel running on out-of-spec hardware", Severity: "low"},
	{Bit: 3, Letter: "R", Name: "forced-unload", Description: "Module force-unloaded (rmmod -f)", Severity: "high"},
	{Bit: 4, Letter: "M", Name: "machine-check", Description: "Processor reported a Machine Check Exception", Severity: "medium"},
	{Bit: 5, Letter: "B", Name: "bad-page", Description: "Bad memory page referenced", Severity: "medium"},
	{Bit: 6, Letter: "U", Name: "userspace-taint", Description: "Userspace-defined taint set", Severity: "low"},
	{Bit: 7, Letter: "D", Name: "kernel-oops", Description: "Kernel has died recently (Oops or BUG)", Severity: "high"},
	{Bit: 8, Letter: "A", Name: "acpi-override", Description: "ACPI table overridden by user", Severity: "medium"},
	{Bit: 9, Letter: "W", Name: "kernel-warning", Description: "Kernel issued a warning", Severity: "low"},
	{Bit: 10, Letter: "C", Name: "staging-driver", Description: "Staging driver loaded", Severity: "medium"},
	{Bit: 11, Letter: "I", Name: "firmware-bug", Description: "Firmware bug workaround active", Severity: "low"},
	{Bit: 12, Letter: "O", Name: "out-of-tree-module", Description: "Out-of-tree kernel module loaded (potential LKM rootkit vector)", Severity: "high"},
	{Bit: 13, Letter: "E", Name: "unsigned-module", Description: "Unsigned kernel module loaded without trusted signature", Severity: "high"},
	{Bit: 14, Letter: "L", Name: "soft-lockup", Description: "Soft lockup previously occurred", Severity: "medium"},
	{Bit: 15, Letter: "K", Name: "live-patched", Description: "Kernel has been live-patched", Severity: "info"},
	{Bit: 16, Letter: "X", Name: "auxiliary-taint", Description: "Auxiliary taint defined for distro use", Severity: "low"},
	{Bit: 17, Letter: "T", Name: "randstruct", Description: "Kernel built with struct randomization plugin", Severity: "info"},
}

var gtfobinsSUID = map[string]bool{
	"python": true, "python3": true, "perl": true, "ruby": true, "bash": true, "sh": true,
	"dash": true, "zsh": true, "find": true, "vim": true, "vi": true, "nano": true,
	"nc": true, "ncat": true, "nmap": true, "awk": true, "gawk": true, "tar": true,
	"zip": true, "curl": true, "wget": true, "gcc": true, "cp": true, "chmod": true,
	"env": true, "php": true, "node": true, "gdb": true, "strace": true, "tcpdump": true,
	"docker": true, "socat": true, "busybox": true,
}

// DecodeKernelTaint decodes /proc/sys/kernel/tainted bitmask into human-readable flags.
func DecodeKernelTaint(mask uint64) KernelTaintReport {
	flags := make([]TaintFlag, 0)
	for _, def := range taintDefinitions {
		if (mask & (1 << def.Bit)) != 0 {
			flags = append(flags, def)
		}
	}
	return KernelTaintReport{
		RawMask: mask,
		Tainted: mask != 0,
		Flags:   flags,
	}
}

// ClassifyPersistence flags suspicious persistence vectors with MITRE ATT&CK attribution.
func ClassifyPersistence(a PersistenceArtifact) PersistenceArtifact {
	a.Severity = "info"
	lower := strings.ToLower(a.Detail + " " + a.Path)
	switch a.Category {
	case "ld-preload":
		a.MITRE = "T1574.006"
		if strings.TrimSpace(a.Detail) != "" {
			a.Suspicious = true
			a.Severity = "critical"
			a.Reason = "Non-empty /etc/ld.so.preload injects shared libraries into every dynamically linked process"
		}
	case "cron":
		a.MITRE = "T1053.003"
		if hasSuspiciousCommand(lower) {
			a.Suspicious = true
			a.Severity = "high"
			a.Reason = "Scheduled cron entry invokes network downloader, shell reverse pipe, base64 or /tmp payload"
		}
	case "systemd":
		a.MITRE = "T1543.002"
		if hasSuspiciousCommand(lower) {
			a.Suspicious = true
			a.Severity = "high"
			a.Reason = "Systemd unit executes binary from temp path or inline shell/network command"
		}
	case "ssh-keys":
		a.MITRE = "T1098.004"
		if strings.Contains(lower, "command=") {
			a.Suspicious = true
			a.Severity = "medium"
			a.Reason = "SSH authorized_keys contains forced command= directive"
		}
	default:
		a.MITRE = "T1546.004"
		if hasSuspiciousCommand(lower) {
			a.Suspicious = true
			a.Severity = "high"
			a.Reason = "Shell initialization hook executes temp or network command"
		}
	}
	return a
}

// ClassifySUID flags unexpected SUID/SGID binaries (GTFOBins or temp directories).
func ClassifySUID(b SUIDBinary) SUIDBinary {
	b.MITRE = "T1548.001"
	b.Severity = "info"
	base := strings.ToLower(filepath.Base(b.Path))
	if strings.HasPrefix(b.Path, "/tmp/") || strings.HasPrefix(b.Path, "/var/tmp/") || strings.HasPrefix(b.Path, "/dev/shm/") {
		b.Suspicious = true
		b.Severity = "critical"
		b.Reason = "SUID/SGID binary located in world-writable temporary directory"
		return b
	}
	if gtfobinsSUID[base] {
		b.Suspicious = true
		b.Severity = "critical"
		b.Reason = fmt.Sprintf("High-risk GTFOBins executable %q has SUID/SGID bit set (trivial local root escalation)", base)
	}
	return b
}

// BuildSweepReport evaluates raw DFIR sweep artifacts and seals the report with a SHA-256 chain hash.
func BuildSweepReport(now time.Time, raw RawHostSweep, activePolicies int) HostSweepReport {
	taint := DecodeKernelTaint(raw.TaintMask)
	hidden := HiddenPIDCheck{
		ProcDirCount:     len(raw.ProcDirPIDs),
		CrossViewChecked: raw.CrossViewChecked,
		HiddenPIDs:       raw.DirectProbePIDs,
		Suspicious:       len(raw.DirectProbePIDs) > 0,
	}
	if hidden.HiddenPIDs == nil {
		hidden.HiddenPIDs = []uint32{}
	}
	if hidden.Suspicious {
		hidden.Detail = fmt.Sprintf("%d PID(s) responded to direct /proc/<pid>/stat probe but were absent from /proc directory listing (LKM getdents rootkit indicator).", len(hidden.HiddenPIDs))
	} else {
		hidden.Detail = fmt.Sprintf("Cross-view verified %d PIDs across /proc directory listing and direct probes; no hidden processes detected.", hidden.ProcDirCount)
	}

	persistence := make([]PersistenceArtifact, 0, len(raw.Persistence))
	for _, p := range raw.Persistence {
		persistence = append(persistence, ClassifyPersistence(p))
	}
	slices.SortStableFunc(persistence, func(a, b PersistenceArtifact) int {
		if a.Suspicious != b.Suspicious {
			if a.Suspicious {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})

	suids := make([]SUIDBinary, 0, len(raw.SUIDBinaries))
	for _, s := range raw.SUIDBinaries {
		suids = append(suids, ClassifySUID(s))
	}
	slices.SortStableFunc(suids, func(a, b SUIDBinary) int {
		if a.Suspicious != b.Suspicious {
			if a.Suspicious {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})

	score := 0
	top := "info"
	totalFindings, critFindings, highFindings := 0, 0, 0
	addFinding := func(sev string, pts int) {
		totalFindings++
		score += pts
		if sev == "critical" {
			critFindings++
		} else if sev == "high" {
			highFindings++
		}
		top = maxSev(top, sev)
	}

	for _, f := range taint.Flags {
		if f.Severity == "high" || f.Severity == "critical" {
			addFinding(f.Severity, 25)
		}
	}
	if hidden.Suspicious {
		addFinding("critical", 50)
	}
	for _, m := range raw.SuspiciousModules {
		_ = m
		addFinding("high", 25)
	}
	for _, p := range persistence {
		if p.Suspicious {
			addFinding(p.Severity, 30)
		}
	}
	for _, s := range suids {
		if s.Suspicious {
			addFinding(s.Severity, 35)
		}
	}
	if score > 100 {
		score = 100
	}

	suspMods := raw.SuspiciousModules
	if suspMods == nil {
		suspMods = []string{}
	}
	rep := HostSweepReport{
		CapturedAt:          now,
		Hostname:            raw.Hostname,
		KernelRelease:       raw.KernelRelease,
		Live:                raw.Live,
		RiskScore:           score,
		OverallSeverity:     top,
		ActivePoliciesCount: activePolicies,
		LoadedModulesCount:  raw.LoadedModules,
		SuspiciousModules:   suspMods,
		TotalFindings:       totalFindings,
		CriticalFindings:    critFindings,
		HighFindings:        highFindings,
		Taint:               taint,
		HiddenPIDs:          hidden,
		Persistence:         persistence,
		SUIDBinaries:        suids,
	}
	rep.ChainHashSHA256 = computeChainHash(rep)
	return rep
}

func hasSuspiciousCommand(s string) bool {
	for _, tok := range []string{
		"/tmp/", "/dev/shm/", "/var/tmp/", "curl ", "wget ", "nc ", "ncat ",
		"bash -i", "sh -i", "base64", "python -c", "python3 -c", "perl -e", "chmod +s",
	} {
		if strings.Contains(s, tok) {
			return true
		}
	}
	return false
}

func computeChainHash(r HostSweepReport) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%d|%d|%d|%d|%d",
		r.CapturedAt.UTC().Format(time.RFC3339),
		r.Hostname, r.KernelRelease, r.Taint.RawMask,
		r.RiskScore, r.TotalFindings, len(r.Persistence), len(r.SUIDBinaries))
	for _, p := range r.Persistence {
		fmt.Fprintf(h, "|P:%s:%v", p.Path, p.Suspicious)
	}
	for _, s := range r.SUIDBinaries {
		fmt.Fprintf(h, "|S:%s:%v", s.Path, s.Suspicious)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func sevRank(s string) int {
	switch s {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func maxSev(a, b string) string {
	if sevRank(b) > sevRank(a) {
		return b
	}
	return a
}
