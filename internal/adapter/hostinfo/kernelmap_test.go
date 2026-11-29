package hostinfo_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
)

func TestReadKernelLiveFromSeparatesKernelAndUserSpace(t *testing.T) {
	root := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("sys/kernel/osrelease", "6.12.118+deb13-amd64\n")
	mustWrite("modules", "ebtable_filter 12288 0 - Live 0x0000000000000000\noverlay 204800 4 - Live 0x0000000000000000\n")
	// PID 1 systemd (user space)
	mustWrite("1/stat", "1 (systemd) S 0 1 1 0 -1 4194560 0 0 0 0 0 0 0 0 20 0 1\n")
	mustWrite("1/status", "Uid:\t0\t0\t0\t0\nThreads:\t1\nVmRSS:\t12800 kB\n")
	mustWrite("1/cmdline", "/sbin/init\x00--splash\x00")
	// PID 2 kthreadd (kernel space)
	mustWrite("2/stat", "2 (kthreadd) S 0 0 0 0 -1 2129984 0 0 0 0 0 0 0 0 20 0 1\n")
	mustWrite("2/status", "Uid:\t0\t0\t0\t0\nThreads:\t1\n")
	// PID 42 kworker (kernel space, child of PID 2)
	mustWrite("42/stat", "42 (kworker/0:1-events) I 2 0 0 0 -1 69238880 0 0 0 0 0 0 0 0 0 -20 1\n")
	mustWrite("42/status", "Uid:\t0\t0\t0\t0\nThreads:\t1\n")
	// PID 500 containerized worker (user space)
	mustWrite("500/stat", "500 (kworkerd) R 1 500 500 0 -1 4194304 0 0 0 0 0 0 0 0 20 0 2\n")
	mustWrite("500/status", "Uid:\t0\t0\t0\t0\nThreads:\t2\nVmRSS:\t4096 kB\n")
	mustWrite("500/cmdline", "/tmp/.x/kworkerd\x00--beacon\x00")
	mustWrite("500/cgroup", "0::/system.slice/docker-95832f7ff52a11112222333344445555.scope\n")

	snap := hostinfo.ReadKernelLiveFrom(root)
	if !snap.Live || snap.KernelRelease != "6.12.118+deb13-amd64" {
		t.Fatalf("unexpected header: live=%v rel=%q", snap.Live, snap.KernelRelease)
	}
	if snap.KernelThreads != 2 || snap.UserProcesses != 2 || snap.RunningNow != 1 || snap.LoadedModules != 2 {
		t.Fatalf("counts kernel=%d user=%d running=%d mods=%d", snap.KernelThreads, snap.UserProcesses, snap.RunningNow, snap.LoadedModules)
	}
	if snap.KernelNodes[1].Subsystem != "workqueue" || snap.KernelNodes[1].Space != kernelmap.SpaceKernel {
		t.Fatalf("unexpected kernel node: %+v", snap.KernelNodes[1])
	}
	if snap.UserNodes[1].ContainerID != "95832f7ff52a1111222233334444555" || snap.UserNodes[1].Subsystem != "container" {
		t.Fatalf("unexpected container node: %+v", snap.UserNodes[1])
	}
}
