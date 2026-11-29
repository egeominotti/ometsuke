// Package kernelmap models a real-time split view of Linux kernel-space threads,
// user-space processes, parent-child relationships, loaded modules and eBPF hook bridges.
package kernelmap

import (
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Space distinguishes Ring 0 kernel threads from Ring 3 user-space processes.
type Space string

const (
	SpaceKernel Space = "kernel"
	SpaceUser   Space = "user"
)

// ProcessNode represents one live process or kernel thread and its parent link.
type ProcessNode struct {
	PID          uint32
	PPID         uint32
	Name         string
	Binary       string
	Cmdline      string
	Space        Space
	Subsystem    string
	State        string
	UID          uint32
	Threads      int
	RSSKB        int64
	ContainerID  string
	Container    string
	RecentEvents int
	ActiveHooks  []string
}

// HookBridge links one user-space process across the eBPF/syscall boundary to a kernel subsystem.
type HookBridge struct {
	PID             uint32
	ProcessName     string
	Binary          string
	Container       string
	Hook            string
	Policy          string
	KernelSubsystem string
	Hits            int
	LastAt          time.Time
}

// KernelModule summarizes one loaded Linux kernel module from /proc/modules.
type KernelModule struct {
	Name      string
	SizeBytes int64
	Instances int
	State     string
}

// Snapshot is one complete real-time kernel-space + user-space topology reading.
type Snapshot struct {
	CapturedAt         time.Time
	Hostname           string
	KernelRelease      string
	Live               bool
	TotalProcesses     int
	KernelThreads      int
	UserProcesses      int
	RunningNow         int
	ContainerProcesses int
	LoadedModules      int
	KernelNodes        []ProcessNode
	UserNodes          []ProcessNode
	Bridges            []HookBridge
	Modules            []KernelModule
}

// ClassifyKernelSubsystem maps a Linux kernel thread name to its subsystem group.
func ClassifyKernelSubsystem(comm string) string {
	c := strings.ToLower(comm)
	switch {
	case strings.HasPrefix(c, "kworker"):
		return "workqueue"
	case strings.HasPrefix(c, "ksoftirqd") || strings.HasPrefix(c, "irq/"):
		return "irq"
	case strings.HasPrefix(c, "rcu"):
		return "rcu"
	case strings.HasPrefix(c, "migration") || strings.HasPrefix(c, "cpuhp") || strings.HasPrefix(c, "idle_inject") || strings.HasPrefix(c, "watchdog"):
		return "scheduler"
	case strings.HasPrefix(c, "kswapd") || strings.HasPrefix(c, "khugepaged") || strings.HasPrefix(c, "kcompactd") || strings.HasPrefix(c, "oom_reaper"):
		return "memory"
	case strings.HasPrefix(c, "jbd2") || strings.HasPrefix(c, "scsi") || strings.HasPrefix(c, "nvme") || strings.HasPrefix(c, "dm_") || strings.HasPrefix(c, "kblockd") || strings.HasPrefix(c, "writeback") || strings.HasPrefix(c, "ext4") || strings.HasPrefix(c, "xfs"):
		return "storage"
	case strings.HasPrefix(c, "netns") || strings.HasPrefix(c, "napi") || strings.HasPrefix(c, "ipv6") || strings.HasPrefix(c, "kstrp"):
		return "network"
	default:
		return "core"
	}
}

// ClassifyHookSubsystem maps a Tetragon kprobe/syscall hook to the target Linux kernel subsystem.
func ClassifyHookSubsystem(hook string) string {
	h := strings.ToLower(hook)
	switch {
	case strings.Contains(h, "tcp_") || strings.Contains(h, "socket") || strings.Contains(h, "net"):
		return "network"
	case strings.Contains(h, "file") || strings.Contains(h, "inode") || strings.Contains(h, "mount") || strings.Contains(h, "unlink") || strings.Contains(h, "chmod") || strings.Contains(h, "chown"):
		return "storage"
	case strings.Contains(h, "memfd") || strings.Contains(h, "userfaultfd") || strings.Contains(h, "process_vm") || strings.Contains(h, "mmap"):
		return "memory"
	case strings.Contains(h, "bpf") || strings.Contains(h, "module") || strings.Contains(h, "kexec") || strings.Contains(h, "io_uring") || strings.Contains(h, "perf"):
		return "core"
	case strings.Contains(h, "bprm") || strings.Contains(h, "ptrace") || strings.Contains(h, "setns") || strings.Contains(h, "unshare") || strings.Contains(h, "setuid") || strings.Contains(h, "capset"):
		return "scheduler"
	default:
		return "core"
	}
}

// ClassifyUserRole labels a user-space process by its operational role.
func ClassifyUserRole(pid uint32, name, binary, containerID string) string {
	if containerID != "" {
		return "container"
	}
	if pid == 1 {
		return "init"
	}
	low := strings.ToLower(name + " " + binary)
	switch {
	case strings.Contains(low, "tetragon") || strings.Contains(low, "ometsuke") || strings.Contains(low, "auditd"):
		return "security"
	case strings.Contains(low, "docker") || strings.Contains(low, "containerd") || strings.Contains(low, "runc") || strings.Contains(low, "kubelet") || strings.Contains(low, "crio"):
		return "runtime"
	case strings.Contains(low, "systemd") || strings.Contains(low, "sshd") || strings.Contains(low, "cron") || strings.Contains(low, "dbus") || strings.Contains(low, "journald"):
		return "daemon"
	default:
		return "workload"
	}
}

// EnrichWithLedger annotates live nodes with Tetragon ledger counts/hooks and constructs eBPF bridge edges.
// When snap.Live is false (e.g. macOS or replay mode), it also synthesizes user nodes from ledger entries.
func EnrichWithLedger(snap Snapshot, entries []ledger.Entry, containerNames map[ledger.ContainerID]string) Snapshot {
	type bridgeKey struct {
		pid  uint32
		hook string
	}
	bridges := make(map[bridgeKey]*HookBridge)
	pidEvents := make(map[uint32]int)
	pidHooks := make(map[uint32][]string)
	synthUsers := make(map[uint32]ProcessNode)

	for _, e := range entries {
		pid := e.Process.PID
		if pid == 0 {
			continue
		}
		pidEvents[pid]++
		hook := e.Hook
		if hook == "" && e.Kind == ledger.KindExec {
			hook = "execve"
		}
		if hook != "" && !slices.Contains(pidHooks[pid], hook) {
			pidHooks[pid] = append(pidHooks[pid], hook)
		}
		cname := containerNames[e.Process.Container]
		if cname == "" && len(e.Process.Container) > 12 {
			cname = string(e.Process.Container[:12])
		}
		if hook != "" {
			bk := bridgeKey{pid: pid, hook: hook}
			br, ok := bridges[bk]
			if !ok {
				br = &HookBridge{
					PID:             pid,
					ProcessName:     shortName(e.Process.Binary),
					Binary:          e.Process.Binary,
					Container:       cname,
					Hook:            hook,
					Policy:          e.Policy,
					KernelSubsystem: ClassifyHookSubsystem(hook),
					LastAt:          e.At,
				}
				bridges[bk] = br
			}
			br.Hits++
			if e.At.After(br.LastAt) {
				br.LastAt = e.At
				if e.Policy != "" {
					br.Policy = e.Policy
				}
			}
		}
		if !snap.Live {
			if _, exists := synthUsers[pid]; !exists {
				name := shortName(e.Process.Binary)
				cid := string(e.Process.Container)
				synthUsers[pid] = ProcessNode{
					PID:         pid,
					PPID:        1,
					Name:        name,
					Binary:      e.Process.Binary,
					Cmdline:     strings.TrimSpace(e.Process.Binary + " " + e.Process.Args),
					Space:       SpaceUser,
					Subsystem:   ClassifyUserRole(pid, name, e.Process.Binary, cid),
					State:       "S",
					UID:         e.Process.UID,
					Threads:     1,
					ContainerID: cid,
					Container:   cname,
				}
			}
		}
	}

	if !snap.Live && len(snap.UserNodes) == 0 {
		for _, n := range synthUsers {
			snap.UserNodes = append(snap.UserNodes, n)
		}
		slices.SortFunc(snap.UserNodes, func(a, b ProcessNode) int { return int(a.PID) - int(b.PID) })
		snap.UserProcesses = len(snap.UserNodes)
		snap.TotalProcesses = snap.KernelThreads + snap.UserProcesses
	}

	containerCount := 0
	for i := range snap.UserNodes {
		n := &snap.UserNodes[i]
		if n.Container == "" && n.ContainerID != "" {
			if name := lookupContainerName(n.ContainerID, containerNames); name != "" {
				n.Container = name
			} else if len(n.ContainerID) > 12 {
				n.Container = n.ContainerID[:12]
			}
		}
		if n.ContainerID != "" {
			containerCount++
		}
		n.RecentEvents = pidEvents[n.PID]
		n.ActiveHooks = slices.Clone(pidHooks[n.PID])
	}
	snap.ContainerProcesses = containerCount

	outBridges := make([]HookBridge, 0, len(bridges))
	for _, b := range bridges {
		outBridges = append(outBridges, *b)
	}
	slices.SortFunc(outBridges, func(a, b HookBridge) int {
		if d := b.Hits - a.Hits; d != 0 {
			return d
		}
		return b.LastAt.Compare(a.LastAt)
	})
	if len(outBridges) > 48 {
		outBridges = outBridges[:48]
	}
	snap.Bridges = outBridges
	return snap
}

func shortName(bin string) string {
	if bin == "" {
		return "process"
	}
	if i := strings.LastIndex(bin, "/"); i >= 0 && i+1 < len(bin) {
		return bin[i+1:]
	}
	return bin
}

func lookupContainerName(cid string, names map[ledger.ContainerID]string) string {
	if n := names[ledger.ContainerID(cid)]; n != "" {
		return n
	}
	for k, v := range names {
		ks := string(k)
		if strings.HasPrefix(cid, ks) || strings.HasPrefix(ks, cid) {
			return v
		}
	}
	return ""
}
