package catalog

var metaEscape = map[string]policyInfo{
	"container-escape":         {"Container escape vectors", "escape", "Observes file opens on container runtime sockets, kernel core_pattern and host cron tables."},
	"esc-capset-change":        {"POSIX capability set changes", "escape", "Observes sys_capset calls that raise or alter effective and permitted process capabilities."},
	"esc-cgroup-release-agent": {"Cgroup release_agent escape", "escape", "Observes writes under /sys/fs/cgroup used in classic cgroup v1 release_agent container escapes."},
	"esc-chown-tampering":      {"Ownership changes (chown)", "escape", "Observes sys_chown, sys_lchown, sys_fchown and sys_fchownat calls used to hijack ownership of sensitive host files."},
	"esc-chroot-breakout":      {"chroot jail manipulation", "escape", "Observes sys_chroot calls used during container root switches and chroot breakout attempts."},
	"esc-crio-podman-sockets":  {"CRI-O and Podman runtime sockets", "escape", "Observes opens of CRI-O, Podman, dockershim and k3s containerd runtime sockets."},
	"esc-docker-kubectl-exec":  {"Container runtime CLI execution", "escape", "Observes execution of docker, kubectl, crictl, ctr, podman and runc from inside workloads."},
	"esc-host-proc-sysrq":      {"Host SysRq and ACPI power writes", "escape", "Observes writes to /proc/sysrq-trigger, /proc/acpi and /sys/power/state."},
	"esc-nsenter-unshare-exec": {"Namespace and capability CLI tools", "escape", "Observes execution of nsenter, unshare, chroot, capsh and setcap binaries."},
	"esc-proc-self-exe-open":   {"Host PID 1 root and namespace traversal", "escape", "Observes opens of /proc/1/root and /proc/1/ns used by privileged containers to enter the host."},
	"esc-setuid-change":        {"UID elevation syscalls", "escape", "Observes sys_setuid, sys_setreuid and sys_setresuid calls targeting UID 0."},
	"esc-sudo-su-exec":         {"Privilege escalation binary execution", "escape", "Observes execution of sudo, su, pkexec and doas binaries."},
	"esc-suid-chmod":           {"File permission changes (chmod)", "escape", "Observes sys_chmod, sys_fchmod, sys_fchmodat and sys_fchmodat2 calls used to plant setuid or executable bits."},
	"namespace-escape":         {"Namespace manipulation (setns/unshare)", "escape", "Observes sys_setns and sys_unshare calls used in container namespace breakouts and privilege escalation."},
}
