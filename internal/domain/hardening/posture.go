// Package hardening evaluates read-only Linux kernel sysctl and LSM posture checks (CIS / KSPP).
package hardening

import (
	"strconv"
	"strings"
)

// Status describes whether one kernel hardening control meets its baseline.
type Status string

const (
	StatusHardened    Status = "hardened"
	StatusExposed     Status = "exposed"
	StatusUnavailable Status = "unavailable"
)

// Check is one read-only CIS/KSPP kernel posture check with copyable remediation.
type Check struct {
	Key           string
	Title         string
	Category      string
	Current       string
	Recommended   string
	Status        Status
	Remediation   string
	RelatedPolicy string
}

// Report aggregates the evaluated kernel posture checks and overall score.
type Report struct {
	Hardened    int
	Exposed     int
	Unavailable int
	Score       int
	Checks      []Check
}

type rule struct {
	key           string
	path          string
	title         string
	category      string
	recommended   string
	remediation   string
	relatedPolicy string
	check         func(raw string) (display string, ok bool)
}

func intAtLeast(min int) func(string) (string, bool) {
	return func(raw string) (string, bool) {
		val := strings.TrimSpace(raw)
		n, err := strconv.Atoi(val)
		if err != nil {
			return val, false
		}
		return val, n >= min
	}
}

func intEqual(want int) func(string) (string, bool) {
	return func(raw string) (string, bool) {
		val := strings.TrimSpace(raw)
		n, err := strconv.Atoi(val)
		if err != nil {
			return val, false
		}
		return val, n == want
	}
}

func parseLockdown(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	for tok := range strings.FieldsSeq(trimmed) {
		if strings.HasPrefix(tok, "[") && strings.HasSuffix(tok, "]") {
			mode := strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]")
			return mode, mode == "integrity" || mode == "confidentiality"
		}
	}
	return trimmed, trimmed == "integrity" || trimmed == "confidentiality"
}

var rules = []rule{
	{
		key: "kernel.kptr_restrict", path: "/proc/sys/kernel/kptr_restrict",
		title: "Hide kernel symbol pointers (KASLR)", category: "Memory & KASLR",
		recommended: ">= 1 (strict: 2)", remediation: "sudo sysctl -w kernel.kptr_restrict=2",
		relatedPolicy: "kh-kallsyms-leak", check: intAtLeast(1),
	},
	{
		key: "kernel.dmesg_restrict", path: "/proc/sys/kernel/dmesg_restrict",
		title: "Restrict dmesg kernel ring buffer", category: "Memory & KASLR",
		recommended: "1", remediation: "sudo sysctl -w kernel.dmesg_restrict=1",
		relatedPolicy: "kh-sysctl-kernel-write", check: intAtLeast(1),
	},
	{
		key: "kernel.yama.ptrace_scope", path: "/proc/sys/kernel/yama/ptrace_scope",
		title: "Restrict ptrace process attachment", category: "Process isolation",
		recommended: ">= 1 (strict: 2)", remediation: "sudo sysctl -w kernel.yama.ptrace_scope=2",
		relatedPolicy: "kh-ptrace-syscall", check: intAtLeast(1),
	},
	{
		key: "kernel.unprivileged_bpf_disabled", path: "/proc/sys/kernel/unprivileged_bpf_disabled",
		title: "Disable unprivileged eBPF syscall", category: "eBPF & modules",
		recommended: ">= 1", remediation: "sudo sysctl -w kernel.unprivileged_bpf_disabled=1",
		relatedPolicy: "bpf-program-load", check: intAtLeast(1),
	},
	{
		key: "net.core.bpf_jit_harden", path: "/proc/sys/net/core/bpf_jit_harden",
		title: "Harden eBPF JIT against spray attacks", category: "eBPF & modules",
		recommended: "2", remediation: "sudo sysctl -w net.core.bpf_jit_harden=2",
		relatedPolicy: "kh-bpf-map-create", check: intAtLeast(2),
	},
	{
		key: "kernel.kexec_load_disabled", path: "/proc/sys/kernel/kexec_load_disabled",
		title: "Disable live kernel replacement (kexec)", category: "eBPF & modules",
		recommended: "1", remediation: "sudo sysctl -w kernel.kexec_load_disabled=1",
		relatedPolicy: "kh-kexec-load", check: intEqual(1),
	},
	{
		key: "kernel.sysrq", path: "/proc/sys/kernel/sysrq",
		title: "Disable Magic SysRq debug key", category: "Kernel controls",
		recommended: "0", remediation: "sudo sysctl -w kernel.sysrq=0",
		relatedPolicy: "esc-host-proc-sysrq", check: intEqual(0),
	},
	{
		key: "fs.protected_symlinks", path: "/proc/sys/fs/protected_symlinks",
		title: "Protect sticky directories against symlink attacks", category: "Filesystem",
		recommended: "1", remediation: "sudo sysctl -w fs.protected_symlinks=1",
		relatedPolicy: "kh-sysctl-vm-fs-write", check: intEqual(1),
	},
	{
		key: "fs.protected_hardlinks", path: "/proc/sys/fs/protected_hardlinks",
		title: "Prevent unowned hardlink privilege abuse", category: "Filesystem",
		recommended: "1", remediation: "sudo sysctl -w fs.protected_hardlinks=1",
		relatedPolicy: "kh-sysctl-vm-fs-write", check: intEqual(1),
	},
	{
		key: "fs.suid_dumpable", path: "/proc/sys/fs/suid_dumpable",
		title: "Disable core dumps for setuid programs", category: "Filesystem",
		recommended: "0", remediation: "sudo sysctl -w fs.suid_dumpable=0",
		relatedPolicy: "fim-kernel-coredump-read", check: intEqual(0),
	},
	{
		key: "vm.mmap_min_addr", path: "/proc/sys/vm/mmap_min_addr",
		title: "Block low-address mmap NULL dereferences", category: "Memory & KASLR",
		recommended: ">= 65536", remediation: "sudo sysctl -w vm.mmap_min_addr=65536",
		relatedPolicy: "kh-sysctl-vm-fs-write", check: intAtLeast(65536),
	},
	{
		key: "kernel.lockdown", path: "/sys/kernel/security/lockdown",
		title: "Linux kernel LSM lockdown mode", category: "LSM & boot",
		recommended: "integrity or confidentiality", remediation: "Set kernel boot parameter lockdown=integrity in /etc/default/grub",
		relatedPolicy: "kh-lsm-securityfs-write", check: parseLockdown,
	},
}

// Evaluate reads every CIS/KSPP posture control using readPath and returns the scored report.
func Evaluate(readPath func(path string) (string, bool)) Report {
	checks := make([]Check, 0, len(rules))
	var hardened, exposed, unavailable int
	for _, r := range rules {
		c := Check{
			Key:           r.key,
			Title:         r.title,
			Category:      r.category,
			Recommended:   r.recommended,
			Remediation:   r.remediation,
			RelatedPolicy: r.relatedPolicy,
		}
		raw, ok := readPath(r.path)
		if !ok {
			c.Status = StatusUnavailable
			c.Current = "unavailable"
			unavailable++
		} else {
			display, pass := r.check(raw)
			c.Current = display
			if pass {
				c.Status = StatusHardened
				hardened++
			} else {
				c.Status = StatusExposed
				exposed++
			}
		}
		checks = append(checks, c)
	}
	evaluated := hardened + exposed
	score := 0
	if evaluated > 0 {
		score = (hardened * 100) / evaluated
	}
	return Report{
		Hardened:    hardened,
		Exposed:     exposed,
		Unavailable: unavailable,
		Score:       score,
		Checks:      checks,
	}
}
