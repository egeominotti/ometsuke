package egresskernel

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"golang.org/x/sys/unix"
)

var errPinOwnership = errors.New("pinned object ownership changed")

var mapNames = [...]string{"policy", "events", "loss", "confirmed"}
var linkNames = [...]string{"connect4", "connect6"}

func specs() [4]*ebpf.MapSpec {
	return [4]*ebpf.MapSpec{
		{Name: "ome_selector", Type: ebpf.ArrayOfMaps, KeySize: 4, ValueSize: 4, MaxEntries: 1, InnerMap: tableSpec()},
		{Name: "ome_attempts", Type: ebpf.RingBuf, MaxEntries: 256 * 1024},
		{Name: "ome_lost", Type: ebpf.Array, KeySize: 4, ValueSize: 8, MaxEntries: 2},
		approvalSpec(),
	}
}

func install(owner string, t egress.Target, fd int, initial image) (ret *binding, err error) {
	var fs unix.Statfs_t
	if err := unix.Statfs(filepath.Dir(pinRoot), &fs); err != nil {
		return nil, err
	}
	if fs.Type != unix.BPF_FS_MAGIC {
		return nil, errors.New("bpffs is unavailable")
	}
	if err := rootDirectory(pinRoot, true); err != nil {
		return nil, err
	}
	b := binding{Target: t, Owner: digest(owner)}
	dir := pinDir(t.Key)
	var maps [4]*ebpf.Map
	for i, s := range specs() {
		m, err := ebpf.NewMap(s)
		if err != nil {
			return nil, fmt.Errorf("creating %s: %w", s.Name, err)
		}
		defer m.Close()
		info, err := m.Info()
		if err != nil {
			return nil, err
		}
		b.Maps[i], _ = info.ID()
		if b.Maps[i] == 0 {
			return nil, errors.New("kernel map identity unavailable")
		}
		maps[i] = m
	}
	if err := initial.publish(maps[0]); err != nil {
		return nil, err
	}
	var links [2]link.Link
	for i, at := range hooks {
		p, err := hookProgram(i, maps)
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", linkNames[i], err)
		}
		defer p.Close()
		l, err := link.AttachRawLink(link.RawLinkOptions{Target: fd, Attach: at, Program: p})
		if err != nil {
			return nil, err
		}
		defer l.Close()
		info, err := l.Info()
		if err != nil {
			return nil, err
		}
		b.Links[i], b.Programs[i] = info.ID, info.Program
		typed, err := link.NewFromID(info.ID)
		if err != nil {
			return nil, err
		}
		defer typed.Close()
		info, err = typed.Info()
		if err != nil {
			return nil, err
		}
		if _, err := checkLink(b, i, info); err != nil {
			return nil, err
		}
		links[i] = l
	}
	// No object has a pin yet. A crash before this write drops both links.
	// After it, cleanup can independently identify every surviving object.
	if err := store(b); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, release(&b))
		}
	}()
	if err := os.Mkdir(dir, 0700); err != nil {
		return nil, err
	}
	for i, m := range maps {
		if err := m.Pin(filepath.Join(dir, mapNames[i])); err != nil {
			return nil, err
		}
	}
	for i, l := range links {
		if err := l.Pin(filepath.Join(dir, linkNames[i])); err != nil {
			return nil, err
		}
	}
	b.Ready = true
	if err := store(b); err != nil {
		return nil, err
	}
	return &b, nil
}

func checkLink(b binding, i int, info *link.Info) (bool, error) {
	cg := info.Cgroup()
	if info.ID != b.Links[i] || info.Program != b.Programs[i] || cg == nil || uint32(cg.AttachType) != uint32(hooks[i]) {
		return false, fmt.Errorf("link ownership mismatch: %w", errPinOwnership)
	}
	// A cgroup link's id becomes zero after it detaches from its target.
	if cg.CgroupId == 0 {
		return false, nil
	}
	if cg.CgroupId != b.Target.Inode {
		return false, fmt.Errorf("link targets a different cgroup: %w", errPinOwnership)
	}
	return true, nil
}

func checkedMap(b *binding, i int) (*ebpf.Map, error) {
	m, err := ebpf.LoadPinnedMap(filepath.Join(pinDir(b.Target.Key), mapNames[i]), nil)
	if err != nil {
		return nil, err
	}
	info, err := m.Info()
	if err != nil {
		m.Close()
		return nil, err
	}
	if id, ok := info.ID(); !ok || id != b.Maps[i] {
		m.Close()
		return nil, fmt.Errorf("map ownership mismatch: %w", errPinOwnership)
	}
	return m, nil
}

func checkedLink(b *binding, i int) (l link.Link, pinned, attached bool, err error) {
	l, err = link.LoadPinnedLink(filepath.Join(pinDir(b.Target.Key), linkNames[i]), nil)
	if err == nil {
		pinned = true
	} else if errors.Is(err, os.ErrNotExist) {
		// A removed pin can still have a live FD. Resolve the recorded id to
		// avoid reporting absence while its program can still make decisions.
		l, err = link.NewFromID(b.Links[i])
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, false, nil
		}
	}
	if err != nil {
		return nil, false, false, err
	}
	info, err := l.Info()
	if err == nil {
		attached, err = checkLink(*b, i, info)
	}
	if err != nil {
		l.Close()
		return nil, false, false, err
	}
	return l, pinned, attached, nil
}

type hookCoverage struct {
	pinned   [2]bool
	attached bool
}

func coverage(b *binding) (hookCoverage, error) {
	var active hookCoverage
	for i := range hooks {
		l, pinned, attached, err := checkedLink(b, i)
		if err != nil {
			return active, err
		}
		if l != nil {
			l.Close()
		}
		active.pinned[i] = pinned && attached
		active.attached = active.attached || attached
	}
	return active, nil
}

// If the pin pathname now names a different object, find the original by
// its recorded ID. Detach it only after checking its program and cgroup too.
func detachOriginal(b *binding, i int) error {
	l, err := link.NewFromID(b.Links[i])
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer l.Close()
	info, err := l.Info()
	if err != nil {
		return err
	}
	active, err := checkLink(*b, i, info)
	if err != nil || !active {
		return err
	}
	return l.Detach()
}

func release(b *binding) error {
	var problems error
	for i := range hooks {
		l, pinned, attached, err := checkedLink(b, i)
		if err != nil {
			problems = errors.Join(problems, err, detachOriginal(b, i))
			continue
		}
		if l == nil {
			continue
		}
		if attached {
			err = l.Detach()
		}
		if err == nil && pinned {
			err = l.Unpin()
		}
		problems = errors.Join(problems, err, l.Close())
	}
	if problems != nil {
		return problems
	}
	// Verify detachment while the ownership journal still exists. A caller
	// may hold a descriptor even after the normal pin has been removed.
	families, err := coverage(b)
	if err != nil {
		return err
	}
	if families.attached {
		return errors.New("original egress hook still attached after cleanup")
	}
	for i := range mapNames {
		m, err := checkedMap(b, i)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		err = errors.Join(m.Unpin(), m.Close())
		if err != nil {
			return err
		}
	}
	if err := os.Remove(pinDir(b.Target.Key)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Remove(recordPath(b.Target.Key))
}
