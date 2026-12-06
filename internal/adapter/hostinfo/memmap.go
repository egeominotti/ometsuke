package hostinfo

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

const memCacheTTL = 1 * time.Second

var (
	memCacheMu   sync.Mutex
	memCacheAt   time.Time
	memCacheData []memmap.RawProcess
	memCacheLive bool
)

// ScanHostMemory scans all live Linux Ring 3 processes from /proc without ever reading /proc/<pid>/mem,
// coalescing rapid polls with a short 1-second TTL cache to avoid repeated mmap_lock contention.
func ScanHostMemory() ([]memmap.RawProcess, bool) {
	memCacheMu.Lock()
	defer memCacheMu.Unlock()
	if !memCacheAt.IsZero() && time.Since(memCacheAt) < memCacheTTL {
		return cloneRawProcesses(memCacheData), memCacheLive
	}
	procs, live := ScanHostMemoryFrom("/proc")
	memCacheData = procs
	memCacheLive = live
	memCacheAt = time.Now()
	return cloneRawProcesses(procs), live
}

func cloneRawProcesses(in []memmap.RawProcess) []memmap.RawProcess {
	if len(in) == 0 {
		return nil
	}
	out := slices.Clone(in)
	for i := range out {
		out[i].Regions = slices.Clone(out[i].Regions)
	}
	return out
}

// ScanHostMemoryFrom scans Ring 3 process VMA metadata from procRoot (injectable for tests).
func ScanHostMemoryFrom(procRoot string) ([]memmap.RawProcess, bool) {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil, false
	}
	out := make([]memmap.RawProcess, 0, 64)
	live := false
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid64, err := strconv.ParseUint(entry.Name(), 10, 32)
		if err != nil || pid64 == 0 {
			continue
		}
		p, ok := readRawProcessMemory(filepath.Join(procRoot, entry.Name()), uint32(pid64))
		if !ok {
			continue
		}
		live = true
		out = append(out, p)
	}
	return out, live
}

// ReadProcessMemory reads one process's live memory maps and totals from /proc/<pid>.
func ReadProcessMemory(pid uint32) (memmap.RawProcess, bool) {
	return ReadProcessMemoryFrom("/proc", pid)
}

// ReadProcessMemoryFrom reads one process's VMA metadata, open FDs, namespaces and exe SHA-256.
func ReadProcessMemoryFrom(procRoot string, pid uint32) (memmap.RawProcess, bool) {
	dir := filepath.Join(procRoot, strconv.FormatUint(uint64(pid), 10))
	p, ok := readRawProcessMemory(dir, pid)
	if !ok {
		return memmap.RawProcess{}, false
	}
	enrichProcessArtifacts(procRoot, dir, &p)
	return p, true
}

func readRawProcessMemory(dir string, pid uint32) (memmap.RawProcess, bool) {
	statRaw, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return memmap.RawProcess{}, false
	}
	comm, _, ppid, flags, ok := parseProcStat(string(statRaw))
	if !ok {
		return memmap.RawProcess{}, false
	}
	// Skip Ring 0 kernel threads (they have no user virtual address space).
	if pid == 2 || ppid == 2 || (flags&pfKthread != 0) {
		return memmap.RawProcess{}, false
	}

	totals := parseMemoryStatus(filepath.Join(dir, "status"))
	if totals.Threads < 1 {
		totals.Threads = 1
	}
	mergeSmapsRollup(filepath.Join(dir, "smaps_rollup"), &totals)

	binary, _ := os.Readlink(filepath.Join(dir, "exe"))
	if binary == "" {
		cmdline := readProcCmdline(filepath.Join(dir, "cmdline"))
		if fields := strings.Fields(cmdline); len(fields) > 0 {
			binary = fields[0]
		} else {
			binary = comm
		}
	}

	mapsRaw, err := os.ReadFile(filepath.Join(dir, "maps"))
	mapsReadable := err == nil
	var regions []memmap.Region
	if mapsReadable {
		regions = parseProcMaps(string(mapsRaw))
	}

	return memmap.RawProcess{
		PID:          pid,
		PPID:         ppid,
		Name:         comm,
		Binary:       binary,
		ContainerID:  readProcContainer(filepath.Join(dir, "cgroup")),
		MapsReadable: mapsReadable,
		Totals:       totals,
		Regions:      regions,
	}, true
}

func parseMemoryStatus(path string) memmap.Totals {
	b, err := os.ReadFile(path)
	if err != nil {
		return memmap.Totals{}
	}
	var t memmap.Totals
	for line := range strings.SplitSeq(string(b), "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		switch key {
		case "VmSize":
			t.VmSizeKB = parseKBField(val)
		case "VmRSS":
			t.RssKB = parseKBField(val)
		case "RssAnon":
			t.AnonKB = parseKBField(val)
		case "RssFile":
			t.FileBackedKB = parseKBField(val)
		case "VmSwap":
			t.SwapKB = parseKBField(val)
		case "VmLck":
			t.LockedKB = parseKBField(val)
		case "Threads":
			t.Threads, _ = strconv.Atoi(val)
		case "Seccomp":
			t.SeccompMode, _ = strconv.Atoi(val)
		case "NoNewPrivs":
			t.NoNewPrivs = val == "1"
		case "CapEff":
			t.CapEff = val
		case "CapPrm":
			t.CapPrm = val
		}
	}
	return t
}

func mergeSmapsRollup(path string, t *memmap.Totals) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		kb := parseKBField(strings.TrimSpace(val))
		switch key {
		case "Rss":
			t.RssKB = kb
		case "Pss":
			t.PssKB = kb
		case "Shared_Clean":
			t.SharedCleanKB = kb
		case "Shared_Dirty":
			t.SharedDirtyKB = kb
		case "Private_Clean":
			t.PrivateCleanKB = kb
		case "Private_Dirty":
			t.PrivateDirtyKB = kb
		case "Anonymous":
			t.AnonKB = kb
		case "Swap":
			t.SwapKB = kb
		case "Locked":
			t.LockedKB = kb
		}
	}
}

func parseProcMaps(raw string) []memmap.Region {
	regions := make([]memmap.Region, 0, 64)
	for line := range strings.SplitSeq(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		startHex, endHex, ok := strings.Cut(fields[0], "-")
		if !ok {
			continue
		}
		start, err1 := strconv.ParseUint(startHex, 16, 64)
		end, err2 := strconv.ParseUint(endHex, 16, 64)
		if err1 != nil || err2 != nil || end < start {
			continue
		}
		perms := fields[1]
		if len(perms) < 4 {
			continue
		}
		inode, _ := strconv.ParseUint(fields[4], 10, 64)
		var pathname string
		if len(fields) >= 6 {
			// Slice strictly after the 5th field (inode) so pathnames containing spaces
			// or tokens matching earlier hex columns are preserved verbatim.
			pathname = sliceAfterNthField(line, 5)
		}
		regions = append(regions, memmap.Region{
			Start:      startHex,
			End:        endHex,
			SizeKB:     int64((end - start) / 1024),
			Perms:      perms[:4],
			Readable:   perms[0] == 'r',
			Writable:   perms[1] == 'w',
			Executable: perms[2] == 'x',
			Private:    perms[3] == 'p',
			Offset:     fields[2],
			Inode:      inode,
			Pathname:   pathname,
		})
	}
	return regions
}

func sliceAfterNthField(s string, n int) string {
	i := 0
	for range n {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		for i < len(s) && s[i] != ' ' && s[i] != '\t' {
			i++
		}
	}
	return strings.TrimSpace(s[i:])
}

func parseKBField(val string) int64 {
	fields := strings.Fields(val)
	if len(fields) == 0 {
		return 0
	}
	n, _ := strconv.ParseInt(fields[0], 10, 64)
	return n
}
