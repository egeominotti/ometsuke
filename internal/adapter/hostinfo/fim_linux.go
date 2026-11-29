//go:build linux

package hostinfo

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/forensics"
)

var criticalHostBinaries = []string{
	"/usr/bin/sudo",
	"/usr/sbin/sshd",
	"/usr/bin/passwd",
	"/usr/bin/su",
	"/bin/sh",
	"/usr/bin/curl",
	"/usr/local/bin/tetragon",
	"/usr/local/bin/ometsuke",
}

// ReadBinaryFIM computes read-only SHA-256 digests of critical host binaries and scans
// running containerized processes for executions sourced from writable overlayfs upperdirs.
func ReadBinaryFIM(baseline map[string]string) forensics.FIMReport {
	host, _ := os.Hostname()
	now := time.Now().UTC()
	var items []forensics.BinaryIntegrityItem

	for _, p := range criticalHostBinaries {
		st, err := os.Stat(p)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		digest, err := hashFileReadOnly(p, 64<<20)
		if err != nil {
			continue
		}
		items = append(items, forensics.BinaryIntegrityItem{
			Path:      p,
			SHA256:    digest,
			SizeBytes: st.Size(),
		})
	}

	// Read-only scan of /proc/<pid>/mountinfo + /proc/<pid>/exe for overlayfs upperdir executions.
	if entries, err := os.ReadDir("/proc"); err == nil {
		seen := map[string]bool{}
		for _, e := range entries {
			if !e.IsDir() || len(e.Name()) == 0 || e.Name()[0] < '0' || e.Name()[0] > '9' {
				continue
			}
			exe, err := os.Readlink(filepath.Join("/proc", e.Name(), "exe"))
			if err != nil || exe == "" || seen[exe] {
				continue
			}
			if !strings.Contains(exe, "/overlay2/") && !strings.Contains(exe, "/diff/") {
				continue
			}
			seen[exe] = true
			if strings.Contains(exe, "/diff/") {
				st, _ := os.Stat(exe)
				var sz int64
				if st != nil {
					sz = st.Size()
				}
				digest, _ := hashFileReadOnly(exe, 32<<20)
				items = append(items, forensics.BinaryIntegrityItem{
					Path:         exe,
					SHA256:       digest,
					SizeBytes:    sz,
					OverlayUpper: true,
				})
			}
		}
	}

	return forensics.BuildFIMReport(now, host, true, items, baseline)
}

func hashFileReadOnly(path string, maxBytes int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, maxBytes)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
