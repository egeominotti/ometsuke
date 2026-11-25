package hostinfo_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

var _ port.HostProbe = hostinfo.Probe{}

func TestTheProbePassesTheContract(t *testing.T) {
	porttest.RunHostProbeContract(t, hostinfo.Probe{})
}

func TestTheHostIsReadOnLinuxOnly(t *testing.T) {
	h := hostinfo.Probe{}.Host(context.Background())
	if runtime.GOOS != "linux" {
		if h.Known || h.Release != "" || h.Arch != "" || h.BTF != health.BTFUnread {
			t.Fatalf("Host off Linux = %+v, want nothing known", h)
		}
		return
	}
	if !h.Known || h.Release == "" || h.Arch == "" {
		t.Fatalf("Host = %+v, want the release and the machine", h)
	}
	_, err := os.Stat("/sys/kernel/btf/vmlinux")
	if want := hostinfo.BTFOf(err); h.BTF != want {
		t.Errorf("BTF = %q, but stat of /sys/kernel/btf/vmlinux = %v", h.BTF, err)
	}
}

func TestBTFIsMissingOnlyWhenTheFileIsNot(t *testing.T) {
	for err, want := range map[error]health.BTF{
		nil:                                    health.BTFPresent,
		fs.ErrNotExist:                         health.BTFMissing,
		fmt.Errorf("stat: %w", fs.ErrNotExist): health.BTFMissing,
		fs.ErrPermission:                       health.BTFUnread,
		errors.New("input/output error"):       health.BTFUnread,
	} {
		if got := hostinfo.BTFOf(err); got != want {
			t.Errorf("BTFOf(%v) = %q, want %q", err, got, want)
		}
	}
}
