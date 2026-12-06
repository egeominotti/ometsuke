package hostinfo

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
)

const (
	pfKthread      uint64 = 0x00200000
	kernelCacheTTL        = 1 * time.Second
)

var (
	kernelCacheMu   sync.Mutex
	kernelCacheAt   time.Time
	kernelCacheSnap kernelmap.Snapshot
)

// ReadKernelLive reads live Linux kernel threads, user-space processes and loaded modules from /proc,
// coalescing rapid polls with a short 1-second TTL cache.
func ReadKernelLive() kernelmap.Snapshot {
	kernelCacheMu.Lock()
	defer kernelCacheMu.Unlock()
	if !kernelCacheAt.IsZero() && time.Since(kernelCacheAt) < kernelCacheTTL {
		return cloneKernelSnapshot(kernelCacheSnap)
	}
	snap := ReadKernelLiveFrom("/proc")
	kernelCacheSnap = snap
	kernelCacheAt = time.Now()
	return cloneKernelSnapshot(snap)
}

func cloneKernelSnapshot(s kernelmap.Snapshot) kernelmap.Snapshot {
	s.KernelNodes = slices.Clone(s.KernelNodes)
	s.UserNodes = slices.Clone(s.UserNodes)
	for i := range s.UserNodes {
		s.UserNodes[i].ActiveHooks = slices.Clone(s.UserNodes[i].ActiveHooks)
	}
	s.Bridges = slices.Clone(s.Bridges)
	s.Modules = slices.Clone(s.Modules)
	return s
}

// ReadKernelLiveFrom reads a kernelmap.Snapshot from procRoot (injectable for deterministic tests).
func ReadKernelLiveFrom(procRoot string) kernelmap.Snapshot {
	now := time.Now().UTC()
	host, _ := os.Hostname()
	snap := kernelmap.Snapshot{
		CapturedAt:    now,
		Hostname:      host,
		KernelRelease: readKernelRelease(procRoot),
		KernelNodes:   []kernelmap.ProcessNode{},
		UserNodes:     []kernelmap.ProcessNode{},
		Bridges:       []kernelmap.HookBridge{},
		Modules:       []kernelmap.KernelModule{},
	}
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return snap
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid64, err := strconv.ParseUint(entry.Name(), 10, 32)
		if err != nil || pid64 == 0 {
			continue
		}
		node, ok := readProcNode(filepath.Join(procRoot, entry.Name()), uint32(pid64))
		if !ok {
			continue
		}
		snap.Live = true
		if node.State == "R" {
			snap.RunningNow++
		}
		if node.Space == kernelmap.SpaceKernel {
			snap.KernelNodes = append(snap.KernelNodes, node)
		} else {
			snap.UserNodes = append(snap.UserNodes, node)
		}
	}
	slices.SortFunc(snap.KernelNodes, func(a, b kernelmap.ProcessNode) int { return int(a.PID) - int(b.PID) })
	slices.SortFunc(snap.UserNodes, func(a, b kernelmap.ProcessNode) int { return int(a.PID) - int(b.PID) })
	snap.Modules = readProcModules(filepath.Join(procRoot, "modules"))
	snap.KernelThreads = len(snap.KernelNodes)
	snap.UserProcesses = len(snap.UserNodes)
	snap.TotalProcesses = snap.KernelThreads + snap.UserProcesses
	snap.LoadedModules = len(snap.Modules)
	return snap
}

func readKernelRelease(procRoot string) string {
	b, err := os.ReadFile(filepath.Join(procRoot, "sys/kernel/osrelease"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readProcNode(dir string, pid uint32) (kernelmap.ProcessNode, bool) {
	statRaw, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return kernelmap.ProcessNode{}, false
	}
	comm, state, ppid, flags, ok := parseProcStat(string(statRaw))
	if !ok {
		return kernelmap.ProcessNode{}, false
	}
	uid, threads, rssKB := readProcStatus(filepath.Join(dir, "status"))
	if threads < 1 {
		threads = 1
	}
	isKernel := pid == 2 || ppid == 2 || (flags&pfKthread != 0)
	if isKernel {
		return kernelmap.ProcessNode{
			PID:       pid,
			PPID:      ppid,
			Name:      comm,
			Binary:    "[" + comm + "]",
			Cmdline:   "[" + comm + "]",
			Space:     kernelmap.SpaceKernel,
			Subsystem: kernelmap.ClassifyKernelSubsystem(comm),
			State:     state,
			UID:       uid,
			Threads:   threads,
			RSSKB:     rssKB,
		}, true
	}
	cmdline := readProcCmdline(filepath.Join(dir, "cmdline"))
	binary, _ := os.Readlink(filepath.Join(dir, "exe"))
	if binary == "" {
		if fields := strings.Fields(cmdline); len(fields) > 0 {
			binary = fields[0]
		} else {
			binary = comm
		}
	}
	cid := readProcContainer(filepath.Join(dir, "cgroup"))
	return kernelmap.ProcessNode{
		PID:         pid,
		PPID:        ppid,
		Name:        comm,
		Binary:      binary,
		Cmdline:     cmdline,
		Space:       kernelmap.SpaceUser,
		Subsystem:   kernelmap.ClassifyUserRole(pid, comm, binary, cid),
		State:       state,
		UID:         uid,
		Threads:     threads,
		RSSKB:       rssKB,
		ContainerID: cid,
	}, true
}

func parseProcStat(raw string) (comm, state string, ppid uint32, flags uint64, ok bool) {
	openIdx := strings.IndexByte(raw, '(')
	closeIdx := strings.LastIndexByte(raw, ')')
	if openIdx < 0 || closeIdx <= openIdx+1 || closeIdx+2 >= len(raw) {
		return "", "", 0, 0, false
	}
	comm = raw[openIdx+1 : closeIdx]
	rest := strings.Fields(raw[closeIdx+2:])
	if len(rest) < 7 {
		return "", "", 0, 0, false
	}
	state = rest[0]
	pp, err := strconv.ParseUint(rest[1], 10, 32)
	if err != nil {
		return "", "", 0, 0, false
	}
	fl, _ := strconv.ParseUint(rest[6], 10, 64)
	return comm, state, uint32(pp), fl, true
}

func readProcStatus(path string) (uid uint32, threads int, rssKB int64) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, 1, 0
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		switch {
		case strings.HasPrefix(line, "Uid:"):
			if f := strings.Fields(line); len(f) >= 2 {
				if v, err := strconv.ParseUint(f[1], 10, 32); err == nil {
					uid = uint32(v)
				}
			}
		case strings.HasPrefix(line, "Threads:"):
			if f := strings.Fields(line); len(f) >= 2 {
				if v, err := strconv.Atoi(f[1]); err == nil {
					threads = v
				}
			}
		case strings.HasPrefix(line, "VmRSS:"):
			if f := strings.Fields(line); len(f) >= 2 {
				if v, err := strconv.ParseInt(f[1], 10, 64); err == nil {
					rssKB = v
				}
			}
		}
	}
	return uid, threads, rssKB
}

func readProcCmdline(path string) string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return ""
	}
	if len(b) > 512 {
		b = b[:512]
	}
	b = bytes.ReplaceAll(b, []byte{0}, []byte{' '})
	return strings.TrimSpace(string(b))
}

func readProcContainer(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		for _, marker := range []string{"docker-", "cri-containerd-", "crio-", "docker/", "containerd/", "crio/"} {
			if _, after, ok := strings.Cut(line, marker); ok {
				rest := after
				if dot := strings.IndexAny(rest, "./\n"); dot > 0 {
					rest = rest[:dot]
				}
				if len(rest) >= 12 && isHex(rest[:12]) {
					return rest[:min(len(rest), 31)]
				}
			}
		}
		if strings.Contains(line, "kubepods") {
			if idx := strings.LastIndexByte(line, '/'); idx >= 0 {
				seg := strings.TrimSpace(line[idx+1:])
				if len(seg) == 64 && isHex(seg) {
					return seg[:31]
				}
			}
		}
	}
	return ""
}

func isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return len(s) > 0
}

func readProcModules(path string) []kernelmap.KernelModule {
	b, err := os.ReadFile(path)
	if err != nil {
		return []kernelmap.KernelModule{}
	}
	out := make([]kernelmap.KernelModule, 0, 64)
	for line := range strings.SplitSeq(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 {
			continue
		}
		sz, _ := strconv.ParseInt(f[1], 10, 64)
		inst, _ := strconv.Atoi(f[2])
		out = append(out, kernelmap.KernelModule{
			Name:      f[0],
			SizeBytes: sz,
			Instances: inst,
			State:     f[4],
		})
	}
	slices.SortFunc(out, func(a, b kernelmap.KernelModule) int {
		if a.SizeBytes != b.SizeBytes {
			if b.SizeBytes > a.SizeBytes {
				return 1
			}
			return -1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}
