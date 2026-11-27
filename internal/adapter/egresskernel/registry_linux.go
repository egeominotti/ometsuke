package egresskernel

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"golang.org/x/sys/unix"
)

const runDir = "/run/ometsuke-egress"
const pinRoot = "/sys/fs/bpf/ometsuke_egress"
const cgRoot = "/sys/fs/cgroup"

type binding struct {
	Owner    string
	Target   egress.Target
	Maps     [4]ebpf.MapID
	Links    [2]link.ID
	Programs [2]ebpf.ProgramID
	Ready    bool
}

func digest(s string) string     { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func recordPath(k string) string { return filepath.Join(runDir, digest(k)+".json") }
func pinDir(k string) string     { return filepath.Join(pinRoot, digest(k)) }

func rootDirectory(path string, create bool) error {
	if create {
		if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	var st unix.Stat_t
	if err := unix.Lstat(path, &st); err != nil {
		return err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Uid != 0 || st.Mode&0777 != 0700 {
		return fmt.Errorf("unsafe ownership or permissions on %s", path)
	}
	return nil
}

func locked(ctx context.Context, create bool, fn func() error) error {
	if err := rootDirectory(runDir, create); err != nil {
		return err
	}
	f, err := os.Open(runDir)
	if err != nil {
		return err
	}
	defer f.Close()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return fn()
		}
		if !errors.Is(err, unix.EWOULDBLOCK) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func store(b binding) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(runDir, "pending-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	err = errors.Join(err, tmp.Close())
	if err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), recordPath(b.Target.Key)); err != nil {
		return err
	}
	dir, err := os.Open(runDir)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func load(k string) (*binding, error) {
	data, err := os.ReadFile(recordPath(k))
	if errors.Is(err, os.ErrNotExist) {
		if _, e := os.Stat(pinDir(k)); errors.Is(e, os.ErrNotExist) {
			return nil, nil
		} else if e != nil {
			return nil, e
		}
		return nil, errors.New("pins without an ownership record")
	}
	if err != nil {
		return nil, err
	}
	var b binding
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	if b.Target.Key != k || b.Target.Generation == "" || b.Owner == "" {
		return nil, errors.New("invalid ownership record")
	}
	return &b, nil
}

func (k *Kernel) owned(key string) (*binding, error) {
	b, err := load(key)
	if b != nil && b.Owner != digest(k.owner) {
		return nil, errors.New("another Ometsuke owner controls this workload")
	}
	return b, err
}

func sameBinding(a, b egress.Target) bool {
	return a.Key == b.Key && a.BootID == b.BootID && a.Generation == b.Generation && a.Inode == b.Inode && a.Cgroup == b.Cgroup
}

func noOverlap(target egress.Target) error {
	files, err := filepath.Glob(filepath.Join(runDir, "*.json"))
	if err != nil {
		return err
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var b binding
		if err := json.Unmarshal(data, &b); err != nil {
			return err
		}
		if b.Target.Key == target.Key {
			continue
		}
		if b.Target.Inode == target.Inode || within(b.Target.Cgroup, target.Cgroup) || within(target.Cgroup, b.Target.Cgroup) {
			return errors.New("another workload already owns an overlapping cgroup")
		}
	}
	return nil
}
func within(root, path string) bool { return root == path || strings.HasPrefix(path, root+"/") }

var errIdentity = errors.New("the workload cgroup identity changed")

func openGroup(t egress.Target) (*os.File, error) {
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return nil, err
	}
	if t.BootID != strings.TrimSpace(string(boot)) || t.Generation == "" || t.Inode == 0 {
		return nil, errIdentity
	}
	if !strings.HasPrefix(t.Cgroup, cgRoot+"/") || filepath.Clean(t.Cgroup) != t.Cgroup || strings.HasSuffix(t.Cgroup, ".slice") {
		return nil, errors.New("not a dedicated workload cgroup")
	}
	base := filepath.Base(t.Cgroup)
	switch {
	case strings.HasPrefix(t.Key, "systemd:"):
		if strings.TrimPrefix(t.Key, "systemd:") != base || !strings.HasSuffix(base, ".service") {
			return nil, errors.New("cgroup does not match unit")
		}
	case strings.HasPrefix(t.Key, "docker:"):
		id := strings.TrimPrefix(t.Key, "docker:")
		if len(id) != 64 || (base != id && base != "docker-"+id+".scope") {
			return nil, errors.New("cgroup does not match container")
		}
	default:
		return nil, errors.New("unsupported workload identity")
	}
	root, err := os.Open(cgRoot)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	fd, err := unix.Openat2(int(root.Fd()), strings.TrimPrefix(t.Cgroup, cgRoot+"/"), &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV})
	if errors.Is(err, os.ErrNotExist) {
		return nil, errIdentity
	}
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), t.Cgroup)
	var st unix.Stat_t
	var fs unix.Statfs_t
	if err := unix.Fstat(fd, &st); err != nil {
		f.Close()
		return nil, err
	}
	if err := unix.Fstatfs(fd, &fs); err != nil {
		f.Close()
		return nil, err
	}
	if fs.Type != unix.CGROUP2_SUPER_MAGIC || st.Ino != t.Inode {
		f.Close()
		return nil, errIdentity
	}
	return f, nil
}
