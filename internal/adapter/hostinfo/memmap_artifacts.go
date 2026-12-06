package hostinfo

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

const (
	maxExeHashBytes = 64 << 20 // 64 MiB cap to keep hashing bounded
	maxOpenFDs      = 128
)

var (
	exeHashMu    sync.Mutex
	exeHashCache = make(map[string]string)
	nsNames      = []string{"mnt", "pid", "net", "ipc", "uts", "user", "cgroup"}
)

// enrichProcessArtifacts reads open FDs, Linux namespaces (compared vs PID 1) and executable SHA-256.
func enrichProcessArtifacts(procRoot, dir string, p *memmap.RawProcess) {
	exeLink, err := os.Readlink(filepath.Join(dir, "exe"))
	if err == nil && strings.HasSuffix(exeLink, " (deleted)") {
		p.ExeDeleted = true
	}
	p.ExeSHA256 = hashProcExe(filepath.Join(dir, "exe"))
	p.OpenFDs = readProcFDs(filepath.Join(dir, "fd"))
	p.Namespaces = readProcNamespaces(procRoot, filepath.Join(dir, "ns"))
}

func hashProcExe(exePath string) string {
	info, err := os.Stat(exePath)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxExeHashBytes {
		return ""
	}
	resolved, _ := os.Readlink(exePath)
	cacheKey := fileIdentity(info) + "|" + resolved + "|" + strconv.FormatInt(info.Size(), 10) + "|" + strconv.FormatInt(info.ModTime().UnixNano(), 10)
	if resolved != "" {
		exeHashMu.Lock()
		if cached, ok := exeHashCache[cacheKey]; ok {
			exeHashMu.Unlock()
			return cached
		}
		exeHashMu.Unlock()
	}

	f, err := os.Open(exePath)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, maxExeHashBytes)); err != nil {
		return ""
	}
	digest := hex.EncodeToString(h.Sum(nil))
	if resolved != "" {
		exeHashMu.Lock()
		if len(exeHashCache) > 512 {
			clear(exeHashCache)
		}
		exeHashCache[cacheKey] = digest
		exeHashMu.Unlock()
	}
	return digest
}

func readProcFDs(fdDir string) []memmap.OpenFD {
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}
	out := make([]memmap.OpenFD, 0, min(len(entries), maxOpenFDs))
	for _, e := range entries {
		if len(out) >= maxOpenFDs {
			break
		}
		n, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		target, err := os.Readlink(filepath.Join(fdDir, e.Name()))
		if err != nil {
			continue
		}
		out = append(out, memmap.OpenFD{FD: n, Target: target})
	}
	slices.SortFunc(out, func(a, b memmap.OpenFD) int { return a.FD - b.FD })
	return out
}

func readProcNamespaces(procRoot, nsDir string) []memmap.NamespaceInfo {
	hostNS := make(map[string]string, len(nsNames))
	for _, name := range nsNames {
		if target, err := os.Readlink(filepath.Join(procRoot, "1", "ns", name)); err == nil {
			hostNS[name] = target
		}
	}
	out := make([]memmap.NamespaceInfo, 0, len(nsNames))
	for _, name := range nsNames {
		target, err := os.Readlink(filepath.Join(nsDir, name))
		if err != nil {
			continue
		}
		out = append(out, memmap.NamespaceInfo{
			Name:       name,
			Inode:      target,
			HostShared: hostNS[name] != "" && target == hostNS[name],
		})
	}
	return out
}
