package memmap

import (
	"fmt"
	"strings"
)

// ClassifyRegion populates Kind, Flags and Severity for a single VMA region.
func ClassifyRegion(r Region, binary string) Region {
	r.Kind = detectKind(r.Pathname, binary)
	r.Flags = nil
	r.Severity = "info"

	if r.Writable && r.Executable {
		r.Flags = append(r.Flags, "rwx")
		r.Severity = maxSeverity(r.Severity, "high")
	}
	if r.Kind == KindMemfd && r.Executable {
		r.Flags = append(r.Flags, "memfd-exec")
		r.Severity = maxSeverity(r.Severity, "critical")
	}
	if r.Kind == KindAnon && r.Executable {
		r.Flags = append(r.Flags, "anon-exec")
		if r.Writable {
			r.Severity = maxSeverity(r.Severity, "critical")
		} else {
			r.Severity = maxSeverity(r.Severity, "high")
		}
	}
	if (r.Kind == KindHeap || r.Kind == KindStack) && r.Executable {
		if r.Kind == KindHeap {
			r.Flags = append(r.Flags, "heap-exec")
		} else {
			r.Flags = append(r.Flags, "stack-exec")
		}
		r.Severity = maxSeverity(r.Severity, "critical")
	}
	if r.Executable && r.Kind != KindMemfd && strings.HasSuffix(r.Pathname, " (deleted)") {
		r.Flags = append(r.Flags, "deleted-exec")
		r.Severity = maxSeverity(r.Severity, "high")
	}
	if r.Executable && isTempPath(r.Pathname) {
		r.Flags = append(r.Flags, "tmp-lib")
		r.Severity = maxSeverity(r.Severity, "high")
	}
	return r
}

func detectKind(path, binary string) RegionKind {
	p := strings.TrimSpace(path)
	switch {
	case p == "":
		return KindAnon
	case p == "[heap]":
		return KindHeap
	case p == "[stack]" || strings.HasPrefix(p, "[stack:"):
		return KindStack
	case p == "[vdso]" || p == "[vvar]" || p == "[vsyscall]" || p == "[vvar_vclock]":
		return KindVDSO
	case strings.HasPrefix(p, "/memfd:") || strings.HasPrefix(p, "memfd:"):
		return KindMemfd
	case strings.HasPrefix(p, "[anon"):
		return KindAnon
	case binary != "" && (p == binary || p == binary+" (deleted)"):
		return KindBinary
	case strings.Contains(p, ".so") || strings.HasPrefix(p, "/lib/") || strings.HasPrefix(p, "/usr/lib/"):
		return KindLibrary
	default:
		return KindFile
	}
}

func isTempPath(path string) bool {
	p := strings.TrimSpace(path)
	return strings.HasPrefix(p, "/tmp/") ||
		strings.HasPrefix(p, "/dev/shm/") ||
		strings.HasPrefix(p, "/var/tmp/")
}

func flagScore(fl string) int {
	switch fl {
	case "memfd-exec", "heap-exec", "stack-exec":
		return 45
	case "anon-exec":
		return 30
	case "rwx", "deleted-exec", "tmp-lib":
		return 25
	default:
		return 10
	}
}

func findingForFlag(fl string, r Region) Finding {
	switch fl {
	case "memfd-exec":
		return Finding{
			Code:        "MEMFD_EXEC",
			Severity:    "critical",
			Title:       "Fileless memfd executable region",
			Detail:      fmt.Sprintf("Executable memory-only mapping %s (%d KiB, %s) backed by memfd.", r.Pathname, r.SizeKB, r.Perms),
			MITRE:       "T1620",
			RegionStart: r.Start,
			Pathname:    r.Pathname,
		}
	case "heap-exec", "stack-exec":
		return Finding{
			Code:        "HEAP_OR_STACK_EXEC",
			Severity:    "critical",
			Title:       "Executable heap or stack segment (NX violation)",
			Detail:      fmt.Sprintf("Region %s at 0x%s (%d KiB) has executable permission %s.", r.Pathname, r.Start, r.SizeKB, r.Perms),
			MITRE:       "T1055",
			RegionStart: r.Start,
			Pathname:    r.Pathname,
		}
	case "anon-exec":
		return Finding{
			Code:        "ANON_EXEC",
			Severity:    r.Severity,
			Title:       "Anonymous executable memory mapping",
			Detail:      fmt.Sprintf("Unbacked anonymous mapping at 0x%s (%d KiB, %s) can host injected shellcode or JIT stubs.", r.Start, r.SizeKB, r.Perms),
			MITRE:       "T1055.012",
			RegionStart: r.Start,
			Pathname:    "[anon]",
		}
	case "deleted-exec":
		return Finding{
			Code:        "DELETED_EXEC",
			Severity:    "high",
			Title:       "Unlinked (deleted) executable or library in memory",
			Detail:      fmt.Sprintf("Executable mapping %s (%d KiB, %s) no longer exists on disk.", r.Pathname, r.SizeKB, r.Perms),
			MITRE:       "T1055",
			RegionStart: r.Start,
			Pathname:    r.Pathname,
		}
	case "tmp-lib":
		return Finding{
			Code:        "TMP_SHARED_OBJECT",
			Severity:    "high",
			Title:       "Executable or shared object loaded from temp path",
			Detail:      fmt.Sprintf("Mapped executable code from world-writable path %s (%s).", r.Pathname, r.Perms),
			MITRE:       "T1574.006",
			RegionStart: r.Start,
			Pathname:    r.Pathname,
		}
	default:
		return Finding{
			Code:        "RWX_MAPPING",
			Severity:    "high",
			Title:       "Writable and executable (RWX) memory page",
			Detail:      fmt.Sprintf("Mapping at 0x%s (%d KiB, %s) violates W^X separation.", r.Start, r.SizeKB, r.Perms),
			MITRE:       "T1055",
			RegionStart: r.Start,
			Pathname:    r.Pathname,
		}
	}
}

func hasPrivilegedCaps(hexMask string) bool {
	s := strings.TrimLeft(strings.TrimSpace(hexMask), "0")
	return s != ""
}

func severityRank(s string) int {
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

func maxSeverity(a, b string) string {
	if severityRank(b) > severityRank(a) {
		return b
	}
	return a
}
