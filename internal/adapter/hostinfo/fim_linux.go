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
			pidDir := filepath.Join("/proc", e.Name())
			exePath := filepath.Join(pidDir, "exe")
			exe, err := os.Readlink(exePath)
			if err != nil || exe == "" {
				continue
			}
			cleanExe := strings.TrimSuffix(exe, " (deleted)")
			upperHit := strings.Contains(cleanExe, "/overlay2/") && strings.Contains(cleanExe, "/diff/")
			displayPath := cleanExe
			if !upperHit {
				if upper := matchOverlayUpperExe(filepath.Join(pidDir, "mountinfo"), cleanExe); upper != "" {
					upperHit = true
					displayPath = upper
				}
			}
			if !upperHit || seen[displayPath] {
				continue
			}
			seen[displayPath] = true
			var sz int64
			if st, err := os.Stat(exePath); err == nil {
				sz = st.Size()
			}
			digest, _ := hashFileReadOnly(exePath, 32<<20)
			items = append(items, forensics.BinaryIntegrityItem{
				Path:         displayPath,
				SHA256:       digest,
				SizeBytes:    sz,
				OverlayUpper: true,
			})
		}
	}

	return forensics.BuildFIMReport(now, host, true, items, baseline)
}

func matchOverlayUpperExe(mountinfoPath, exe string) string {
	if !strings.HasPrefix(exe, "/") {
		return ""
	}
	b, err := os.ReadFile(mountinfoPath)
	if err != nil {
		return ""
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		before, after, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}
		left := strings.Fields(before)
		right := strings.Fields(after)
		if len(left) < 5 || len(right) < 3 || right[0] != "overlay" {
			continue
		}
		mountPoint := left[4]
		if mountPoint != "/" && exe != mountPoint && !strings.HasPrefix(exe, mountPoint+"/") {
			continue
		}
		for opt := range strings.SplitSeq(right[2], ",") {
			upper, ok := strings.CutPrefix(opt, "upperdir=")
			if !ok || upper == "" {
				continue
			}
			rel := strings.TrimPrefix(exe, mountPoint)
			rel = strings.TrimPrefix(rel, "/")
			if rel == "" {
				continue
			}
			candidate := filepath.Join(upper, rel)
			if st, err := os.Stat(candidate); err == nil && st.Mode().IsRegular() {
				return candidate
			}
		}
	}
	return ""
}

func hashFileReadOnly(path string, maxBytes int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > maxBytes {
		return "", io.ErrShortBuffer
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", err
	}
	if n > maxBytes {
		return "", io.ErrShortBuffer
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
