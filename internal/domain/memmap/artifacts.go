package memmap

import (
	"fmt"
	"strings"
)

// ClassifyOpenFD classifies one Linux file descriptor target for DFIR analysis.
func ClassifyOpenFD(fd OpenFD) OpenFD {
	t := strings.TrimSpace(fd.Target)
	switch {
	case strings.HasPrefix(t, "socket:["):
		fd.Kind = "socket"
	case strings.HasPrefix(t, "pipe:["):
		fd.Kind = "pipe"
	case strings.HasPrefix(t, "/memfd:") || strings.HasPrefix(t, "memfd:") || strings.Contains(t, "anon_inode:[memfd"):
		fd.Kind = "memfd"
		fd.Suspicious = true
		fd.Reason = "In-memory file descriptor (potential fileless staging)"
	case strings.HasPrefix(t, "/dev/pts/"):
		fd.Kind = "pty"
	case isSensitiveFDPath(t):
		fd.Kind = "sensitive"
		fd.Suspicious = true
		fd.Reason = "Sensitive credential, device or container runtime socket open"
	case strings.HasSuffix(t, " (deleted)"):
		fd.Kind = "deleted"
		fd.Suspicious = true
		fd.Reason = "Open file handle to an unlinked/deleted file on disk"
	default:
		fd.Kind = "file"
	}
	return fd
}

func isSensitiveFDPath(p string) bool {
	for _, needle := range []string{
		"/etc/shadow", "/etc/gshadow", "docker.sock", "containerd.sock", "crio.sock",
		"/dev/mem", "/dev/kmem", "/proc/kcore", "/.ssh/", "/.aws/", "kubeconfig",
	} {
		if strings.Contains(p, needle) {
			return true
		}
	}
	return false
}

// AnalyzeProcessArtifacts evaluates ELF deletion, open FDs and namespace isolation against PID 1.
func AnalyzeProcessArtifacts(raw RawProcess) ([]OpenFD, []Finding, int, string) {
	fds := make([]OpenFD, 0, len(raw.OpenFDs))
	findings := make([]Finding, 0)
	score := 0
	top := "info"

	if raw.ExeDeleted {
		score += 35
		top = maxSeverity(top, "high")
		findings = append(findings, Finding{
			Code:     "DELETED_BINARY_EXE",
			Severity: "high",
			Title:    "Running executable has been deleted from disk",
			Detail:   fmt.Sprintf("Executable %s is unlinked while running (common in fileless droppers and process hollowing).", raw.Binary),
			MITRE:    "T1070.004",
			Pathname: raw.Binary,
		})
	}

	hasPTY := false
	hasSocket := false
	memfdCount := 0
	sensCount := 0
	delCount := 0
	for _, rawFD := range raw.OpenFDs {
		fd := ClassifyOpenFD(rawFD)
		fds = append(fds, fd)
		switch fd.Kind {
		case "pty":
			hasPTY = true
		case "socket":
			hasSocket = true
		case "memfd":
			memfdCount++
			if memfdCount <= 2 {
				score += 30
				top = maxSeverity(top, "high")
				findings = append(findings, Finding{
					Code:     "MEMFD_OPEN_FD",
					Severity: "high",
					Title:    "Anonymous in-memory file descriptor (memfd) open",
					Detail:   fmt.Sprintf("FD %d holds open handle to %s (common in fileless ELF staging).", fd.FD, fd.Target),
					MITRE:    "T1620",
					Pathname: fd.Target,
				})
			}
		case "sensitive":
			sensCount++
			if sensCount <= 2 {
				score += 30
				top = maxSeverity(top, "high")
				findings = append(findings, Finding{
					Code:     "SENSITIVE_OPEN_FD",
					Severity: "high",
					Title:    "Sensitive host file or runtime socket open",
					Detail:   fmt.Sprintf("FD %d holds open handle to %s.", fd.FD, fd.Target),
					MITRE:    "T1003",
					Pathname: fd.Target,
				})
			}
		case "deleted":
			delCount++
			if delCount <= 2 {
				score += 15
				top = maxSeverity(top, "medium")
				findings = append(findings, Finding{
					Code:     "DELETED_OPEN_FD",
					Severity: "medium",
					Title:    "Open file descriptor references deleted file",
					Detail:   fmt.Sprintf("FD %d references unlinked path %s.", fd.FD, fd.Target),
					MITRE:    "T1070.004",
					Pathname: fd.Target,
				})
			}
		}
	}

	if raw.ContainerID != "" && hasPTY && hasSocket {
		score += 20
		top = maxSeverity(top, "medium")
		findings = append(findings, Finding{
			Code:     "CONTAINER_PTY_WITH_SOCKET",
			Severity: "medium",
			Title:    "Interactive PTY paired with active socket inside container",
			Detail:   "Containerized process holds both a pseudo-terminal (/dev/pts/*) and an open socket.",
			MITRE:    "T1059",
		})
	}

	if raw.ContainerID != "" {
		shared := make([]string, 0)
		for _, ns := range raw.Namespaces {
			if ns.HostShared && (ns.Name == "pid" || ns.Name == "net" || ns.Name == "mnt") {
				shared = append(shared, ns.Name)
			}
		}
		if len(shared) > 0 {
			score += 35
			top = maxSeverity(top, "high")
			findings = append(findings, Finding{
				Code:     "CONTAINER_HOST_NS",
				Severity: "high",
				Title:    "Container shares privileged host namespace(s)",
				Detail:   fmt.Sprintf("Containerized process shares host PID 1 namespace(s): %s.", strings.Join(shared, ", ")),
				MITRE:    "T1611",
			})
		}
	}
	return fds, findings, score, top
}
