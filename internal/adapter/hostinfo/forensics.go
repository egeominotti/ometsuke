package hostinfo

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/forensics"
)

// RunForensicsSweep performs a read-only Linux host DFIR sweep across / and /proc.
func RunForensicsSweep(observedPIDs []uint32) forensics.RawHostSweep {
	return RunForensicsSweepFrom("/", "/proc", observedPIDs)
}

// RunForensicsSweepFrom performs a read-only DFIR sweep against injectable rootFS and procRoot.
func RunForensicsSweepFrom(rootFS, procRoot string, observedPIDs []uint32) forensics.RawHostSweep {
	host, _ := os.Hostname()
	raw := forensics.RawHostSweep{
		Hostname:      host,
		KernelRelease: readKernelRelease(procRoot),
		ProcDirPIDs:   make(map[uint32]bool),
		Persistence:   []forensics.PersistenceArtifact{},
		SUIDBinaries:  []forensics.SUIDBinary{},
	}

	if b, err := os.ReadFile(filepath.Join(procRoot, "sys/kernel/tainted")); err == nil {
		raw.Live = true
		raw.TaintMask, _ = strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	}

	raw.ProcDirPIDs = readProcDirPIDs(procRoot)
	if len(raw.ProcDirPIDs) > 0 {
		raw.Live = true
	}

	// Cross-view hidden PID detection: probe observed PIDs missing from /proc readdir.
	// Filter out non-leader Linux thread IDs (Tgid != pid) and processes spawned after the first readdir.
	checked := len(raw.ProcDirPIDs)
	seenProbe := make(map[uint32]bool)
	var candidates []uint32
	for _, pid := range observedPIDs {
		if pid == 0 || raw.ProcDirPIDs[pid] || seenProbe[pid] {
			continue
		}
		seenProbe[pid] = true
		checked++
		pidDir := filepath.Join(procRoot, strconv.FormatUint(uint64(pid), 10))
		if _, err := os.Stat(filepath.Join(pidDir, "stat")); err == nil {
			if isNonLeaderThread(filepath.Join(pidDir, "status"), pid) {
				continue
			}
			candidates = append(candidates, pid)
		}
	}
	if len(candidates) > 0 {
		recheck := readProcDirPIDs(procRoot)
		for _, pid := range candidates {
			if !recheck[pid] {
				raw.DirectProbePIDs = append(raw.DirectProbePIDs, pid)
			}
		}
	}
	raw.CrossViewChecked = checked

	mods := readProcModules(filepath.Join(procRoot, "modules"))
	raw.LoadedModules = len(mods)
	for _, m := range mods {
		if m.State != "Live" {
			raw.SuspiciousModules = append(raw.SuspiciousModules, fmt.Sprintf("%s (%s)", m.Name, m.State))
		}
	}

	if !raw.Live {
		return raw
	}
	raw.Persistence = scanPersistence(rootFS)
	raw.SUIDBinaries = scanSUIDBinaries(rootFS)
	return raw
}

func scanPersistence(rootFS string) []forensics.PersistenceArtifact {
	out := make([]forensics.PersistenceArtifact, 0, 24)
	// 1. /etc/ld.so.preload
	if b, err := os.ReadFile(filepath.Join(rootFS, "etc/ld.so.preload")); err == nil {
		txt := strings.TrimSpace(string(b))
		if txt != "" {
			out = append(out, forensics.PersistenceArtifact{
				Category: "ld-preload",
				Path:     "/etc/ld.so.preload",
				Detail:   truncateLine(txt, 160),
			})
		}
	}

	// 2. /etc/crontab and /etc/cron.d/*
	appendCronFile(&out, filepath.Join(rootFS, "etc/crontab"), "/etc/crontab")
	if entries, err := os.ReadDir(filepath.Join(rootFS, "etc/cron.d")); err == nil {
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			appendCronFile(&out, filepath.Join(rootFS, "etc/cron.d", e.Name()), "/etc/cron.d/"+e.Name())
		}
	}

	// 3. /etc/systemd/system/*.service & *.timer (operator-installed units)
	if entries, err := os.ReadDir(filepath.Join(rootFS, "etc/systemd/system")); err == nil {
		for _, e := range entries {
			if e.IsDir() || (!strings.HasSuffix(e.Name(), ".service") && !strings.HasSuffix(e.Name(), ".timer")) {
				continue
			}
			full := filepath.Join(rootFS, "etc/systemd/system", e.Name())
			b, err := os.ReadFile(full)
			if err != nil {
				continue
			}
			execLine := extractSystemdExec(string(b))
			out = append(out, forensics.PersistenceArtifact{
				Category: "systemd",
				Path:     "/etc/systemd/system/" + e.Name(),
				Detail:   execLine,
			})
		}
	}

	// 4. /root/.ssh/authorized_keys (metadata only: count + key types, NEVER raw key material)
	if b, err := os.ReadFile(filepath.Join(rootFS, "root/.ssh/authorized_keys")); err == nil {
		keyCount := 0
		types := make([]string, 0, 4)
		hasCmd := false
		for line := range strings.SplitSeq(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			keyCount++
			if strings.Contains(strings.ToLower(line), "command=") {
				hasCmd = true
			}
			fields := strings.Fields(line)
			if len(fields) > 0 && len(types) < 4 {
				types = append(types, fields[0])
			}
		}
		if keyCount > 0 {
			detail := fmt.Sprintf("%d authorized key(s) (%s)", keyCount, strings.Join(types, ", "))
			if hasCmd {
				detail += " · command= present"
			}
			out = append(out, forensics.PersistenceArtifact{
				Category: "ssh-keys",
				Path:     "/root/.ssh/authorized_keys",
				Detail:   detail,
			})
		}
	}

	// 5. /etc/rc.local
	if b, err := os.ReadFile(filepath.Join(rootFS, "etc/rc.local")); err == nil {
		if active := firstActiveLine(string(b)); active != "" {
			out = append(out, forensics.PersistenceArtifact{
				Category: "shell-init",
				Path:     "/etc/rc.local",
				Detail:   truncateLine(active, 160),
			})
		}
	}
	return out
}

func appendCronFile(out *[]forensics.PersistenceArtifact, fsPath, displayPath string) {
	b, err := os.ReadFile(fsPath)
	if err != nil {
		return
	}
	active := firstActiveLine(string(b))
	if active == "" {
		return
	}
	*out = append(*out, forensics.PersistenceArtifact{
		Category: "cron",
		Path:     displayPath,
		Detail:   truncateLine(active, 160),
	})
}

func extractSystemdExec(content string) string {
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ExecStart=") {
			return truncateLine(line, 160)
		}
	}
	return "unit file installed"
}

func firstActiveLine(content string) string {
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "SHELL=") || strings.HasPrefix(line, "PATH=") {
			continue
		}
		return line
	}
	return ""
}

func scanSUIDBinaries(rootFS string) []forensics.SUIDBinary {
	// Scan volatile world-writable paths first so high-risk SUIDs are never evicted by the 100-entry cap.
	dirs := []string{"tmp", "var/tmp", "dev/shm", "usr/bin", "usr/sbin", "bin", "sbin"}
	seen := make(map[string]bool)
	out := make([]forensics.SUIDBinary, 0, 32)
	for _, rel := range dirs {
		dirPath := filepath.Join(rootFS, rel)
		resolved, err := filepath.EvalSymlinks(dirPath)
		if err != nil || seen[resolved] {
			continue
		}
		seen[resolved] = true
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
				continue
			}
			info, err := e.Info()
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if info.Mode()&(os.ModeSetuid|os.ModeSetgid) == 0 {
				continue
			}
			special := 0
			if info.Mode()&os.ModeSetuid != 0 {
				special += 4
			}
			if info.Mode()&os.ModeSetgid != 0 {
				special += 2
			}
			perm := fmt.Sprintf("%d%03o", special, info.Mode().Perm())
			out = append(out, forensics.SUIDBinary{
				Path:      "/" + rel + "/" + e.Name(),
				Mode:      perm,
				SizeBytes: info.Size(),
			})
			if len(out) >= 100 {
				return out
			}
		}
	}
	return out
}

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

func isNonLeaderThread(statusPath string, pid uint32) bool {
	b, err := os.ReadFile(statusPath)
	if err != nil {
		return false
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.HasPrefix(line, "Tgid:") {
			if fields := strings.Fields(line); len(fields) >= 2 {
				if tgid, err := strconv.ParseUint(fields[1], 10, 32); err == nil && tgid > 0 {
					return uint32(tgid) != pid
				}
			}
			return false
		}
	}
	return false
}

func truncateLine(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "\n", " ; ")
	r := []rune(s)
	if len(r) > maxLen && maxLen > 1 {
		return string(r[:maxLen-1]) + "…"
	}
	return s
}
