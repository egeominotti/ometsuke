package hostinfo

import (
	"os"
	"strconv"
	"strings"
)

func readProcDirPIDs(procRoot string) map[uint32]bool {
	out := make(map[uint32]bool)
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			if pid, err := strconv.ParseUint(e.Name(), 10, 32); err == nil && pid > 0 {
				out[uint32(pid)] = true
			}
		}
	}
	return out
}

func extractSSHKeyType(line string) string {
	for f := range strings.FieldsSeq(line) {
		if strings.HasPrefix(f, "ssh-") || strings.HasPrefix(f, "ecdsa-") || strings.HasPrefix(f, "sk-") {
			return f
		}
	}
	for f := range strings.FieldsSeq(line) {
		return f
	}
	return ""
}

func isLeaderProcess(statusPath string, pid uint32) (leader bool, exists bool) {
	b, err := os.ReadFile(statusPath)
	if err != nil {
		return false, false
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.HasPrefix(line, "Tgid:") {
			if fields := strings.Fields(line); len(fields) >= 2 {
				if tgid, err := strconv.ParseUint(fields[1], 10, 32); err == nil && tgid > 0 {
					return uint32(tgid) == pid, true
				}
			}
			return true, true
		}
	}
	return true, true
}

func truncateLine(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "\n", " ; ")
	r := []rune(s)
	if len(r) > maxLen && maxLen > 1 {
		return string(r[:maxLen-1]) + "…"
	}
	return s
}
