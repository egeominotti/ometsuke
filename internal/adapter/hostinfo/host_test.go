package hostinfo_test

import (
	"context"
	"os"
	"runtime"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/app/port"
)

var _ port.HostProbe = hostinfo.Probe{}

func TestTheHostIsReadOnLinuxOnly(t *testing.T) {
	h := hostinfo.Probe{}.Host(context.Background())
	if runtime.GOOS != "linux" {
		if h.Known || h.Release != "" || h.Arch != "" || h.BTF {
			t.Fatalf("Host off Linux = %+v, want nothing known", h)
		}
		return
	}
	if !h.Known || h.Release == "" || h.Arch == "" {
		t.Fatalf("Host = %+v, want the release and the machine", h)
	}
	_, err := os.Stat("/sys/kernel/btf/vmlinux")
	if h.BTF != (err == nil) {
		t.Errorf("BTF = %v, but stat of /sys/kernel/btf/vmlinux = %v", h.BTF, err)
	}
}
