package hostinfo

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/hardening"
)

const maxPostureFileBytes = 256

// ReadPosture reads CIS/KSPP sysctl and LSM lockdown settings from the host filesystem (read-only).
func ReadPosture() hardening.Report {
	return ReadPostureFrom("/")
}

// ReadPostureFrom evaluates kernel posture checks relative to root (used by tests and Linux hosts).
func ReadPostureFrom(root string) hardening.Report {
	return hardening.Evaluate(func(path string) (string, bool) {
		clean := filepath.Clean(path)
		if !strings.HasPrefix(clean, "/proc/sys/") && clean != "/sys/kernel/security/lockdown" {
			return "", false
		}
		full := filepath.Join(root, strings.TrimPrefix(clean, "/"))
		f, err := os.Open(full)
		if err != nil {
			return "", false
		}
		defer f.Close()
		buf, err := io.ReadAll(io.LimitReader(f, maxPostureFileBytes))
		if err != nil {
			return "", false
		}
		return string(buf), true
	})
}
