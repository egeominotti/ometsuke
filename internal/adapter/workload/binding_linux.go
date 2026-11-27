package workload

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"golang.org/x/sys/unix"
)

type binding struct {
	pidfd, dirfd     int
	boot, membership string
	inode            uint64
}

func bindProcess(pid int) (*binding, error) {
	if pid <= 1 {
		return nil, errs.Conflict("No dedicated workload process", "Select a running service with a main process.")
	}
	pfd, err := unix.PidfdOpen(pid, 0)
	if err != nil {
		return nil, errs.Unavailable("Cannot pin workload process", "The process exited or this host cannot open its pidfd.")
	}
	b := &binding{pidfd: pfd, dirfd: -1}
	ok := false
	defer func() {
		if !ok {
			b.close()
		}
	}()
	b.membership, err = processCgroup(pid)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return nil, err
	}
	b.boot = strings.TrimSpace(string(data))
	if b.boot == "" {
		return nil, errs.Unavailable("Boot identity unavailable", "Read the host boot ID before selecting a workload.")
	}
	root, err := unix.Open(cgroupRoot, unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_PATH, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(root)
	b.dirfd, err = unix.Openat2(root, strings.TrimPrefix(b.membership, "/"), &unix.OpenHow{Flags: unix.O_DIRECTORY | unix.O_PATH | unix.O_CLOEXEC, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV})
	if err != nil {
		return nil, errs.Unavailable("Cannot open workload cgroup", "The local cgroup path is unavailable or ambiguous.")
	}
	var st unix.Stat_t
	var fs unix.Statfs_t
	if err := unix.Fstat(b.dirfd, &st); err != nil {
		return nil, err
	}
	if err := unix.Fstatfs(b.dirfd, &fs); err != nil || fs.Type != unix.CGROUP2_SUPER_MAGIC {
		return nil, errs.Unavailable("Unified cgroup hierarchy required", "Select a host using cgroup v2.")
	}
	b.inode = st.Ino
	ok = true
	return b, nil
}

func processCgroup(pid int) (string, error) {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cgroup"))
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if name, ok := strings.CutPrefix(line, "0::"); ok && filepath.IsAbs(name) && name != "/" && filepath.Clean(name) == name && !strings.HasSuffix(name, " (deleted)") {
			return name, nil
		}
	}
	return "", errs.Conflict("No dedicated cgroup", "The selected process has no usable unified cgroup membership.")
}

func (b *binding) current(pid int) bool {
	fds := []unix.PollFd{{Fd: int32(b.pidfd), Events: unix.POLLIN}}
	n, err := unix.Poll(fds, 0)
	if err != nil || n != 0 {
		return false
	}
	path, err := processCgroup(pid)
	if err != nil || path != b.membership {
		return false
	}
	var st unix.Stat_t
	return unix.Stat(filepath.Join(cgroupRoot, path), &st) == nil && st.Ino == b.inode
}

func (b *binding) close() {
	if b.dirfd >= 0 {
		_ = unix.Close(b.dirfd)
	}
	_ = unix.Close(b.pidfd)
}

// CheckRecoveryHost rejects a service sandbox that could see an empty private
// registry or bpffs and mistake it for the host's effective state.
func CheckRecoveryHost() error {
	if os.Geteuid() != 0 {
		return errors.New("local egress recovery requires root on the host")
	}
	for _, path := range []string{"/sys/fs/bpf", "/run", "/sys/fs/cgroup"} {
		host, err := os.Stat(filepath.Join("/proc/1/root", path))
		if err != nil {
			return err
		}
		own, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !os.SameFile(host, own) {
			return fmt.Errorf("%s must refer to the host filesystem", path)
		}
	}
	var fs unix.Statfs_t
	if err := unix.Statfs("/sys/fs/bpf", &fs); err != nil || fs.Type != unix.BPF_FS_MAGIC {
		return errors.New("host bpffs must be mounted at /sys/fs/bpf")
	}
	return nil
}
