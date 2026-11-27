package egresskernel

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/cilium/ebpf"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

func observingLabTarget(t *testing.T) (*Kernel, egress.Target) {
	t.Helper()
	if os.Getenv("OMETSUKE_LAB_EGRESS_OBSERVE") != "1" {
		t.Skip("requires a disposable cgroup and bpffs")
	}
	target := disposableTarget(t)
	k := New(t.TempDir())
	k.Verify = func(context.Context, egress.Target) error { return nil }
	t.Cleanup(func() {
		if err := k.Prepare(context.Background(), target.Key); err != nil {
			t.Error(err)
		}
	})
	if _, err := k.Apply(t.Context(), target, egress.Command{Action: "observe"}); err != nil {
		t.Fatal(err)
	}
	return k, target
}

func TestLabRecoverMissingOwnedMapPins(t *testing.T) {
	k, tg := observingLabTarget(t)
	b, err := load(tg.Key)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range mapNames {
		if err := os.Remove(filepath.Join(pinDir(tg.Key), name)); err != nil {
			t.Fatal(err)
		}
	}
	s, err := New(k.owner).RecoverStatus(t.Context(), tg.Key, tg.Generation)
	if err != nil || s.Mode != "observe" || !s.IPv4 || !s.IPv6 {
		t.Fatalf("missing map rescue: %+v, %v", s, err)
	}
	for i := range mapNames {
		m, err := checkedMap(b, i)
		if err != nil {
			t.Fatal(err)
		}
		m.Close()
	}
}

func TestLabRecoverInterruptedObservation(t *testing.T) {
	for _, installed := range []int{0, 1, 4, 5, 6} {
		t.Run(strconv.Itoa(installed), func(t *testing.T) {
			k, tg := observingLabTarget(t)
			b, err := load(tg.Key)
			if err != nil {
				t.Fatal(err)
			}
			b.Ready = false
			if err := store(*b); err != nil {
				t.Fatal(err)
			}
			names := append(append([]string{}, mapNames[:]...), linkNames[:]...)
			for _, n := range names[installed:] {
				if err := os.Remove(filepath.Join(pinDir(tg.Key), n)); err != nil {
					t.Fatal(err)
				}
			}
			if installed == 0 {
				if err := os.Remove(pinDir(tg.Key)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := k.Status(t.Context(), tg); err == nil {
				t.Fatal("reported uncommitted attachment as healthy")
			}
			var s egress.Status
			if installed%2 == 1 {
				s, err = k.Reconcile(t.Context(), tg)
			} else {
				s, err = New(k.owner).RecoverStatus(t.Context(), tg.Key, tg.Generation)
			}
			if err != nil || s.Mode != "inactive" || s.IPv4 || s.IPv6 {
				t.Fatalf("interrupted installation: %+v %v", s, err)
			}
			if b, err := load(tg.Key); err != nil || b != nil {
				t.Fatalf("stale record: %v %v", b, err)
			}
			s, err = k.Apply(t.Context(), tg, egress.Command{Action: "observe"})
			if err != nil || !s.IPv4 || !s.IPv6 {
				t.Fatalf("fresh observation: %+v %v", s, err)
			}
		})
	}
}

func TestLabExplicitObserveRepairsMissingLinks(t *testing.T) {
	k, tg := observingLabTarget(t)
	for _, n := range []int{1, 2} {
		for _, name := range linkNames[:n] {
			if err := os.Remove(filepath.Join(pinDir(tg.Key), name)); err != nil {
				t.Fatal(err)
			}
		}
		s, err := k.Status(t.Context(), tg)
		if err != nil {
			t.Fatal(err)
		}
		if n == 2 && (s.Mode != "inactive" || s.IPv4 || s.IPv6) {
			t.Fatalf("reported detached binding as live: %+v", s)
		}
		if n == 1 && (s.Mode != "observe" || s.IPv4 || !s.IPv6) {
			t.Fatalf("partial binding: %+v", s)
		}
		if _, err := k.Apply(t.Context(), tg, egress.Command{Action: "observe", Revision: "invalid"}); err == nil {
			t.Fatal("accepted invalid candidate during repair")
		}
		s, err = k.Apply(t.Context(), tg, egress.Command{Action: "observe"})
		if err != nil || s.Mode != "observe" || !s.IPv4 || !s.IPv6 {
			t.Fatalf("observe repair: %+v %v", s, err)
		}
	}
}

func TestLabReconcileIgnoresHealthyOrNewerBindings(t *testing.T) {
	k, tg := observingLabTarget(t)
	b, err := load(tg.Key)
	if err != nil {
		t.Fatal(err)
	}
	s, err := k.Reconcile(t.Context(), tg)
	if err != nil || s.Mode != "observe" {
		t.Fatalf("healthy: %+v %v", s, err)
	}
	b.Ready = false
	if err := store(*b); err != nil {
		t.Fatal(err)
	}
	stale := tg
	stale.Generation = "old"
	if _, err := k.Reconcile(t.Context(), stale); err == nil {
		t.Fatal("accepted incorrect generation")
	}
	got, err := load(tg.Key)
	if err != nil || got == nil || got.Links != b.Links {
		t.Fatalf("reconciled a newer binding: %+v %v", got, err)
	}
}

func TestLabRecoveryPreservesForeignMap(t *testing.T) {
	k, tg := observingLabTarget(t)
	path := filepath.Join(pinDir(tg.Key), mapNames[0])
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	foreign, err := ebpf.NewMap(approvalSpec())
	if err != nil {
		t.Fatal(err)
	}
	defer foreign.Close()
	if err := foreign.Pin(path); err != nil {
		t.Fatal(err)
	}
	defer foreign.Unpin()
	if _, err := k.RecoverStatus(t.Context(), tg.Key, tg.Generation); !errors.Is(err, errPinOwnership) {
		t.Fatalf("failed to surface foreign pin: %v", err)
	}
	still, err := ebpf.LoadPinnedMap(path, nil)
	if err != nil {
		t.Fatalf("foreign pin removed: %v", err)
	}
	still.Close()
}
