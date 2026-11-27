package egresskernel

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/cilium/ebpf/link"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"golang.org/x/sys/unix"
)

// This opt-in test only attaches in observation mode. Each connect targets
// loopback and the child is born directly in the disposable leaf cgroup.
func TestLabObserve(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_EGRESS_OBSERVE") != "1" {
		t.Skip("requires an isolated lab cgroup and bpffs")
	}
	k := New(t.TempDir())
	k.Verify = func(context.Context, egress.Target) error { return nil }
	target := disposableTarget(t)
	cg := target.Cgroup
	defer func() {
		if err := k.Prepare(context.Background(), target.Key); err != nil {
			t.Error(err)
		}
	}()
	porttest.RunEgressKernelContract(t, k, target)
	rules, err := egress.Normalize([]egress.Rule{{Address: "127.0.0.1", Port: 443}})
	if err != nil {
		t.Fatal(err)
	}
	command := egress.Command{Action: "observe", Revision: egress.Revision(rules), Rules: rules}
	status, err := k.Apply(t.Context(), target, command)
	if err != nil {
		t.Fatalf("attach: %+v", err)
	}
	if !status.IPv4 || !status.IPv6 || status.Mode != "observe" {
		t.Fatalf("status %+v", status)
	}
	if _, err := New("another owner").Status(t.Context(), target); err == nil {
		t.Fatal("foreign owner accepted")
	}
	// A sibling makes the same connections. Only the descendant's attempts
	// should arrive in the workload's ring.
	runConnect(t, nil)
	sub, err := os.MkdirTemp(cg, "ometsuke-child-*.service")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(sub)
	leaf, err := os.Open(sub)
	if err != nil {
		t.Fatal(err)
	}
	defer leaf.Close()
	var childStat unix.Stat_t
	if err := unix.Fstat(int(leaf.Fd()), &childStat); err != nil {
		t.Fatal(err)
	}
	nested := target
	nested.Key = "systemd:" + filepath.Base(sub)
	nested.Cgroup = sub
	nested.Inode = childStat.Ino
	if _, err := k.Apply(t.Context(), nested, egress.Command{Action: "observe"}); err == nil {
		_ = k.Prepare(t.Context(), nested.Key)
		t.Fatal("accepted overlapping descendant")
	}
	runConnect(t, leaf)
	rows, loss, err := k.Drain(t.Context(), target)
	if err != nil || loss != 0 || len(rows) != 4 {
		t.Fatalf("drain %+v, %d, %v", rows, loss, err)
	}
	for i, tc := range []struct {
		addr, verdict string
		port          uint16
	}{{"127.0.0.1", "allowed", 443}, {"::1", "outside", 443}, {"127.0.0.1", "allowed", 443}, {"::", "outside", 0}} {
		if rows[i].Address != tc.addr || rows[i].Port != tc.port || rows[i].Verdict != tc.verdict || rows[i].Revision != command.Revision {
			t.Fatalf("row %d: %+v", i, rows[i])
		}
	}
	offline := New(k.owner)
	if err := offline.Recover(t.Context(), target.Key, "wrong"); err == nil {
		t.Fatal("recovered wrong generation")
	}
	if err := offline.Recover(t.Context(), target.Key, target.Generation); err != nil {
		t.Fatal(err)
	}
	// Remove one owned link to exercise partial coverage and standalone
	// recovery. The remaining family must continue observing.
	ip6, err := link.LoadPinnedLink(filepath.Join(pinDir(target.Key), linkNames[1]), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := ip6.Detach(); err != nil {
		t.Fatal(err)
	}
	if err := ip6.Unpin(); err != nil {
		t.Fatal(err)
	}
	ip6.Close()
	status, err = k.Status(t.Context(), target)
	if err != nil || !status.IPv4 || status.IPv6 {
		t.Fatalf("partial: %+v %v", status, err)
	}
	if err := offline.Recover(t.Context(), target.Key, target.Generation); err != nil {
		t.Fatal(err)
	}
	k.Resolve = func(context.Context, string) (egress.Target, error) { return target, nil }
	if err := k.Retire(t.Context(), target); err == nil {
		t.Fatal("retired a running target")
	}
	k.Resolve = func(context.Context, string) (egress.Target, error) { return egress.Target{}, context.DeadlineExceeded }
	if err := k.Retire(t.Context(), target); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	stale := target
	stale.Generation = "older"
	k.Resolve = func(context.Context, string) (egress.Target, error) { return egress.Target{}, errs.ErrNotFound }
	if err := k.Retire(t.Context(), stale); err != nil {
		t.Fatal(err)
	}
	status, err = k.Status(t.Context(), target)
	if err != nil || !status.IPv4 {
		t.Fatalf("stale retirement touched new generation: %+v %v", status, err)
	}
	if err := k.Retire(t.Context(), target); err != nil {
		t.Fatal(err)
	}
	if err := offline.Prepare(t.Context(), target.Key); err != nil {
		t.Fatal(err)
	}
	s, err := k.Status(t.Context(), target)
	if err != nil || s.Mode != "inactive" {
		t.Fatalf("cleanup: %+v, %v", s, err)
	}
}

func TestConnectChild(t *testing.T) {
	if os.Getenv("OMETSUKE_TEST_EGRESS_CONNECT_CHILD") != "1" {
		t.Skip("child process only")
	}
	for _, s := range []unix.Sockaddr{
		&unix.SockaddrInet4{Port: 443, Addr: [4]byte{127, 0, 0, 1}},
		&unix.SockaddrInet6{Port: 443, Addr: netip.IPv6Loopback().As16()},
		&unix.SockaddrInet6{Port: 443, Addr: netip.MustParseAddr("::ffff:127.0.0.1").As16()},
		&unix.SockaddrInet6{},
	} {
		family := unix.AF_INET6
		if _, ok := s.(*unix.SockaddrInet4); ok {
			family = unix.AF_INET
		}
		fd, err := unix.Socket(family, unix.SOCK_STREAM, unix.IPPROTO_TCP)
		if err != nil {
			t.Fatal(err)
		}
		err = unix.Connect(fd, s)
		unix.Close(fd)
		if err != nil && !errors.Is(err, unix.ECONNREFUSED) {
			t.Fatal(err)
		}
	}
}

func runConnect(t *testing.T, fd *os.File) {
	t.Helper()
	child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestConnectChild$")
	child.Env = append(os.Environ(), "OMETSUKE_TEST_EGRESS_CONNECT_CHILD=1")
	if fd != nil {
		child.SysProcAttr = &syscall.SysProcAttr{UseCgroupFD: true, CgroupFD: int(fd.Fd())}
	}
	if out, err := child.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
}
