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

	if entries, err := os.ReadDir(procRoot); err == nil {
		raw.Live = true
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if pid, err := strconv.ParseUint(e.Name(), 10, 32); err == nil && pid > 0 {
				raw.ProcDirPIDs[uint32(pid)] = true
			}
		}
	}

	// Cross-view hidden PID detection: probe observed PIDs missing from /proc readdir.
	checked := len(raw.ProcDirPIDs)
	seenProbe := make(map[uint32]bool)
	for _, pid := range observedPIDs {
		if pid == 0 || raw.ProcDirPIDs[pid] || seenProbe[pid] {
			continue
		}
		seenProbe[pid] = true
		checked++
		if _, err := os.Stat(filepath.Join(procRoot, strconv.FormatUint(uint64(pid), 10), "stat")); err == nil {
			raw.DirectProbePIDs = append(raw.DirectProbePIDs, pid)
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
	dirs := []string{"usr/bin", "usr/sbin", "bin", "sbin", "tmp", "var/tmp", "dev/shm"}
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

func truncateLine(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ; ")
	if len(s) > max {
		return s[:max-1] + "…"
	}
	return s
}
