package egresskernel

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"golang.org/x/sys/unix"
)

// Two independent processes contend for an unattached cgroup. Exactly one
// can claim it; its observation must survive abrupt process exit.
func TestLabKernelOwnershipAcrossProcesses(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_EGRESS_OBSERVE") != "1" {
		t.Skip("requires a disposable cgroup and bpffs")
	}
	target := disposableTarget(t)
	data, err := json.Marshal(target)
	if err != nil {
		t.Fatal(err)
	}
	owners := [2]string{t.TempDir(), t.TempDir()}
	var children [2]*exec.Cmd
	for i, owner := range owners {
		c := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestKernelOwnerChild$")
		c.Env = append(os.Environ(), "OMETSUKE_EGRESS_TEST_TARGET="+string(data), "OMETSUKE_EGRESS_TEST_OWNER="+owner)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		children[i] = c
	}
	for _, c := range children {
		var exit *exec.ExitError
		if err := c.Wait(); err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 42) {
			t.Fatal(err)
		}
	}
	b, err := load(target.Key)
	if err != nil || b == nil {
		t.Fatalf("no binding: %v", err)
	}
	successes := 0
	for i, c := range children {
		if c.ProcessState.ExitCode() != 0 {
			continue
		}
		successes++
		k := New(owners[i])
		defer func() {
			if err := k.Prepare(context.Background(), target.Key); err != nil {
				t.Error(err)
			}
		}()
		if b.Owner != digest(owners[i]) {
			t.Fatal("winning process and recorded owner differ")
		}
		s, err := k.Status(t.Context(), target)
		if err != nil || s.Mode != "observe" || !s.IPv4 || !s.IPv6 {
			t.Fatalf("after owner exited: %+v %v", s, err)
		}
		if err := k.Recover(t.Context(), target.Key, target.Generation); err != nil {
			t.Fatal(err)
		}
	}
	if successes != 1 {
		t.Fatalf("expected one winner; got %d", successes)
	}
}

func TestKernelOwnerChild(t *testing.T) {
	data := os.Getenv("OMETSUKE_EGRESS_TEST_TARGET")
	if data == "" {
		t.Skip("subprocess only")
	}
	var target egress.Target
	if err := json.Unmarshal([]byte(data), &target); err != nil {
		t.Fatal(err)
	}
	k := New(os.Getenv("OMETSUKE_EGRESS_TEST_OWNER"))
	k.Verify = func(context.Context, egress.Target) error { return nil }
	if _, err := k.Apply(t.Context(), target, egress.Command{Action: "observe"}); err != nil {
		if strings.Contains(err.Error(), "another Ometsuke owner") {
			os.Exit(42)
		}
		t.Fatal(err)
	}
	os.Exit(0)
}

func disposableTarget(t *testing.T) egress.Target {
	t.Helper()
	cg, err := os.MkdirTemp(cgRoot, "ometsuke-race-*.service")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Remove(cg); err != nil {
			t.Error(err)
		}
	})
	var st unix.Stat_t
	if err := unix.Stat(cg, &st); err != nil {
		t.Fatal(err)
	}
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		t.Fatal(err)
	}
	return egress.Target{Key: "systemd:" + filepath.Base(cg), Enforceable: true, Kind: "systemd", Generation: "race", BootID: strings.TrimSpace(string(boot)), Cgroup: cg, Inode: st.Ino}
}
