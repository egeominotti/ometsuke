package view_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

var (
	_ app.Viewer = (*view.Service)(nil)
	_ app.Feed   = (*live.Hub)(nil)
)

var base = time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)

// cid is the container of seed, 31 characters as Tetragon reports it.
const cid ledger.ContainerID = "9c41d07be2a1f3c5d8e0b7a6c4f2e1d"

// seed stores the chain node -> sh -> sh -> kworkerd in container cid, plus a
// kprobe entry of kworkerd, and returns that kprobe entry.
func seed(t *testing.T, uow port.UnitOfWork) ledger.Entry {
	t.Helper()
	exec := func(id, parent ledger.ExecID, pid uint32, bin string, after time.Duration) ledger.Entry {
		return porttest.MakeEntry(t, porttest.Spec{
			Kind: ledger.KindExec, Exec: id, Parent: parent, PID: pid,
			Binary: bin, Container: cid, At: base.Add(after * time.Second),
		})
	}
	kprobe := porttest.MakeEntry(t, porttest.Spec{
		Kind: ledger.KindKprobe, Exec: "kworkerd", Parent: "sh2", PID: 52714,
		Binary: "/tmp/.x/kworkerd", Container: cid, Hook: "security_file_open",
		At: base.Add(10 * time.Second),
	})
	es := []ledger.Entry{
		exec("node", "ghost", 1, "/usr/bin/node", 1),
		exec("sh1", "node", 52699, "/bin/sh", 2),
		exec("sh2", "sh1", 52707, "/bin/sh", 3),
		exec("kworkerd", "sh2", 52714, "/tmp/.x/kworkerd", 4),
		kprobe,
	}
	err := uow.Do(context.Background(), func(r port.Repos) error {
		if err := porttest.AddEntries(context.Background(), r.Entries(), es...); err != nil {
			return err
		}
		if err := r.Processes().Upsert(context.Background(), ledger.ProcessUpdates(es)); err != nil {
			return err
		}
		return r.Containers().Put(context.Background(), ledger.Container{ID: cid, Name: "checkout-api", Image: "shop:1"})
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	return kprobe
}

func TestEntryDetailWithLineage(t *testing.T) {
	uow := porttest.NewStore()
	kprobe := seed(t, uow)

	d, err := view.New(uow).Entry(context.Background(), kprobe.ID)
	if err != nil {
		t.Fatalf("Entry: %v", err)
	}
	if d.Entry.ID != kprobe.ID {
		t.Errorf("entry ID = %q, want %q", d.Entry.ID, kprobe.ID)
	}
	if d.Process.Binary != "/tmp/.x/kworkerd" {
		t.Errorf("process binary = %q", d.Process.Binary)
	}
	if d.Container.Name != "checkout-api" {
		t.Errorf("container name = %q", d.Container.Name)
	}
	var bins []string
	for _, p := range d.Lineage {
		bins = append(bins, p.Binary)
	}
	want := []string{"/bin/sh", "/bin/sh", "/usr/bin/node"}
	if len(bins) != len(want) {
		t.Fatalf("lineage = %v, want %v", bins, want)
	}
	for i := range want {
		if bins[i] != want[i] {
			t.Fatalf("lineage = %v, want %v", bins, want)
		}
	}
}

func TestEntryDetailWithoutStoredProcess(t *testing.T) {
	uow := porttest.NewStore()
	orphan := porttest.MakeEntry(t, porttest.Spec{
		Kind: ledger.KindKprobe, Exec: "lost", Binary: "/bin/x", Hook: "h", At: base,
	})
	err := uow.Do(context.Background(), func(r port.Repos) error {
		return porttest.AddEntries(context.Background(), r.Entries(), orphan)
	})
	if err != nil {
		t.Fatal(err)
	}

	d, err := view.New(uow).Entry(context.Background(), orphan.ID)
	if err != nil {
		t.Fatalf("Entry: %v", err)
	}
	if d.Process.ExecID != "lost" || d.Process.Binary != "/bin/x" {
		t.Errorf("process = %+v, want the entry's own", d.Process)
	}
	if len(d.Lineage) != 0 {
		t.Errorf("lineage = %v, want empty", d.Lineage)
	}
	if d.Container != (ledger.Container{}) {
		t.Errorf("container = %+v, want zero", d.Container)
	}
}

func TestEntryDetailWithUnstoredContainer(t *testing.T) {
	uow := porttest.NewStore()
	e := porttest.MakeEntry(t, porttest.Spec{
		Kind: ledger.KindExec, Exec: "x", Binary: "/bin/x", Container: "gone", At: base,
	})
	err := uow.Do(context.Background(), func(r port.Repos) error {
		return porttest.AddEntries(context.Background(), r.Entries(), e)
	})
	if err != nil {
		t.Fatal(err)
	}
	d, err := view.New(uow).Entry(context.Background(), e.ID)
	if err != nil {
		t.Fatalf("Entry: %v", err)
	}
	if d.Container != (ledger.Container{ID: "gone"}) {
		t.Errorf("container = %+v, want only the ID", d.Container)
	}
}

func TestEntryNotFound(t *testing.T) {
	_, err := view.New(porttest.NewStore()).Entry(context.Background(), "nope")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestEntriesRejectsBadLimit(t *testing.T) {
	_, err := view.New(porttest.NewStore()).Entries(context.Background(), ledger.Query{Limit: -1})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}

func TestEntriesReturnsNewestFirst(t *testing.T) {
	uow := porttest.NewStore()
	kprobe := seed(t, uow)
	page, err := view.New(uow).Entries(context.Background(), ledger.Query{Limit: 2})
	if err != nil {
		t.Fatalf("Entries: %v", err)
	}
	if len(page.Entries) != 2 || page.Entries[0].ID != kprobe.ID || page.Next == nil {
		t.Fatalf("page = %+v, want 2 entries starting with the kprobe and a Next", page)
	}
}

func TestTree(t *testing.T) {
	uow := porttest.NewStore()
	seed(t, uow)
	// A second child of node, started before sh1, must come first.
	early := porttest.MakeEntry(t, porttest.Spec{
		Kind: ledger.KindExec, Exec: "early", Parent: "node", Binary: "/bin/early",
		Container: cid, At: base,
	})
	err := uow.Do(context.Background(), func(r port.Repos) error {
		return r.Processes().Upsert(context.Background(), ledger.ProcessUpdates([]ledger.Entry{early}))
	})
	if err != nil {
		t.Fatal(err)
	}

	tree, err := view.New(uow).Tree(context.Background(), cid)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}
	roots := tree.Roots
	if tree.Truncated || len(roots) != 1 || roots[0].Process.Binary != "/usr/bin/node" {
		t.Fatalf("roots = %+v, want the single root node", roots)
	}
	kids := roots[0].Children
	if len(kids) != 2 || kids[0].Process.ExecID != "early" || kids[1].Process.ExecID != "sh1" {
		t.Fatalf("children = %+v, want early then sh1", kids)
	}
}

// countNodes counts the processes of a forest.
func countNodes(ns []ledger.TreeNode) int {
	n := len(ns)
	for _, node := range ns {
		n += countNodes(node.Children)
	}
	return n
}

func TestTreeKeepsTheMostRecentlyStarted(t *testing.T) {
	for _, tc := range []struct {
		processes, want, roots int
		truncated              bool
	}{
		// p0000, the oldest, is the parent of all the others; left out, it
		// makes each of them a root.
		{ledger.TreeLimit + 1, ledger.TreeLimit, ledger.TreeLimit, true},
		{3, 3, 1, false},
	} {
		uow := porttest.NewStore()
		var ps []ledger.Process
		for i := range tc.processes {
			p := ledger.Process{
				ExecID: ledger.ExecID(fmt.Sprintf("p%04d", i)), Container: cid,
				Started: base.Add(time.Duration(i) * time.Second)}
			if i > 0 {
				p.Parent = "p0000"
			}
			ps = append(ps, p)
		}
		err := uow.Do(context.Background(), func(r port.Repos) error {
			return r.Processes().Upsert(context.Background(), ps)
		})
		if err != nil {
			t.Fatal(err)
		}
		tree, err := view.New(uow).Tree(context.Background(), cid)
		if err != nil {
			t.Fatalf("Tree: %v", err)
		}
		if got := countNodes(tree.Roots); got != tc.want || len(tree.Roots) != tc.roots || tree.Truncated != tc.truncated {
			t.Errorf("%d processes: tree holds %d in %d roots, truncated %v; want %d in %d, %v",
				tc.processes, got, len(tree.Roots), tree.Truncated, tc.want, tc.roots, tc.truncated)
		}
	}
}

func TestTreeRequiresContainer(t *testing.T) {
	_, err := view.New(porttest.NewStore()).Tree(context.Background(), "")
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}
