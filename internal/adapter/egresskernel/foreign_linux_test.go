package egresskernel

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cilium/ebpf/link"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

// An independently owned observation links the same two families on a sibling.
// Replace one pin with a second reference to its link. Recovery must release
// every provable original and leave the foreign program, link and pin intact.
func TestLabForeignPinIsPreserved(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_EGRESS_OBSERVE") != "1" {
		t.Skip("requires an isolated cgroup and bpffs")
	}
	a, b := disposableTarget(t), disposableTarget(t)
	k := New(t.TempDir())
	k.Verify = func(context.Context, egress.Target) error { return nil }
	for _, tg := range []egress.Target{a, b} {
		defer func() {
			if err := k.Prepare(context.Background(), tg.Key); err != nil {
				t.Error(err)
			}
		}()
		if _, err := k.Apply(t.Context(), tg, egress.Command{Action: "observe"}); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(pinDir(a.Key), linkNames[1])
	original, err := link.LoadPinnedLink(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	if err := original.Unpin(); err != nil {
		t.Fatal(err)
	}
	other, err := load(b.Key)
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := link.NewFromID(other.Links[1])
	if err != nil {
		t.Fatal(err)
	}
	defer duplicate.Close()
	if err := duplicate.Pin(path); err != nil {
		t.Fatal(err)
	}
	defer duplicate.Unpin()
	if _, err := k.Status(t.Context(), a); err == nil {
		t.Fatal("reported coverage for a foreign link")
	}
	before, err := original.Info()
	if err != nil || before.Cgroup().CgroupId != a.Inode {
		t.Fatalf("read-only status detached the original: %+v %v", before, err)
	}
	if err := k.Recover(t.Context(), a.Key, a.Generation); err == nil {
		t.Fatal("recovery silently accepted a foreign pin")
	}
	active, err := original.Info()
	if err != nil || active.Cgroup().CgroupId != 0 {
		t.Fatalf("still attached to original workload: %+v %v", active, err)
	}
	pinned, err := link.LoadPinnedLink(path, nil)
	if err != nil {
		t.Fatalf("foreign pin removed: %v", err)
	}
	defer pinned.Close()
	i, err := pinned.Info()
	if err != nil || i.ID != other.Links[1] || i.Cgroup().CgroupId != b.Inode {
		t.Fatalf("foreign link changed: %+v %v", i, err)
	}
	s, err := k.Status(t.Context(), b)
	if err != nil || !s.IPv4 || !s.IPv6 {
		t.Fatalf("lost sibling coverage: %+v %v", s, err)
	}
}
