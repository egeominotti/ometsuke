package hardening_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/hardening"
)

func TestEvaluateScoresHardenedExposedAndUnavailable(t *testing.T) {
	files := map[string]string{
		"/proc/sys/kernel/kptr_restrict":             "2\n",
		"/proc/sys/kernel/dmesg_restrict":            "0\n",
		"/proc/sys/kernel/yama/ptrace_scope":         "1\n",
		"/proc/sys/kernel/unprivileged_bpf_disabled": "1\n",
		"/proc/sys/net/core/bpf_jit_harden":          "0\n",
		"/proc/sys/kernel/kexec_load_disabled":       "1\n",
		"/proc/sys/kernel/sysrq":                     "0\n",
		"/proc/sys/fs/protected_symlinks":            "1\n",
		"/proc/sys/fs/protected_hardlinks":           "1\n",
		"/proc/sys/fs/suid_dumpable":                 "0\n",
		"/proc/sys/vm/mmap_min_addr":                 "65536\n",
		"/sys/kernel/security/lockdown":              "none [integrity] confidentiality\n",
	}
	report := hardening.Evaluate(func(path string) (string, bool) {
		v, ok := files[path]
		return v, ok
	})
	if len(report.Checks) != 12 {
		t.Fatalf("checks = %d, want 12", len(report.Checks))
	}
	if report.Hardened != 10 || report.Exposed != 2 || report.Unavailable != 0 {
		t.Fatalf("got hardened=%d exposed=%d unavailable=%d, want 10/2/0", report.Hardened, report.Exposed, report.Unavailable)
	}
	if report.Score != 83 {
		t.Fatalf("score = %d, want 83", report.Score)
	}
}

func TestEvaluateHandlesNonLinuxHostsGracefully(t *testing.T) {
	report := hardening.Evaluate(func(string) (string, bool) { return "", false })
	if report.Unavailable != 12 || report.Score != 0 {
		t.Fatalf("got unavailable=%d score=%d, want 12/0", report.Unavailable, report.Score)
	}
}
