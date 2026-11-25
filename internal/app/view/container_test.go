package view_test

import (
	"context"
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// fullID is a 64-character ID whose first 31 characters are cid.
const fullID = string(cid) + "0123456789abcdef0123456789abcdef0"

func TestTreeFindsTheContainerByShortAndFullID(t *testing.T) {
	uow := porttest.NewStore()
	seed(t, uow)
	for _, asked := range []string{string(cid)[:12], fullID, string(cid)} {
		tree, err := view.New(uow).Tree(context.Background(), ledger.ContainerID(asked))
		if err != nil || len(tree.Roots) != 1 || tree.Roots[0].Process.Binary != "/usr/bin/node" {
			t.Errorf("Tree(%s) = %+v, %v, want the seeded tree", asked, tree.Roots, err)
		}
	}
}

func TestTreeOfAnUnknownContainerIsNotFound(t *testing.T) {
	uow := porttest.NewStore()
	seed(t, uow)
	if _, err := view.New(uow).Tree(context.Background(), "0123456789ab"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if _, err := view.New(uow).Tree(context.Background(), "c1"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("malformed: err = %v, want ErrInvalid", err)
	}
}

func TestEntriesFilterByContainerPrefix(t *testing.T) {
	uow := porttest.NewStore()
	seed(t, uow)
	v := view.New(uow)
	for _, asked := range []string{string(cid)[:12], fullID} {
		page, err := v.Entries(context.Background(), ledger.Query{Container: ledger.ContainerID(asked)})
		if err != nil || len(page.Entries) != 5 {
			t.Errorf("container=%s: %d entries, %v; want 5", asked, len(page.Entries), err)
		}
	}
	page, err := v.Entries(context.Background(), ledger.Query{Container: "0123456789ab"})
	if err != nil || len(page.Entries) != 0 || page.Next != nil {
		t.Errorf("unknown container: %+v, %v; want an empty last page", page, err)
	}
}

func TestAmbiguousContainerIsInvalid(t *testing.T) {
	uow := porttest.NewStore()
	seed(t, uow)
	twin := ledger.ContainerID(string(cid)[:12] + "fffffffffffffffffff")
	err := uow.Do(context.Background(), func(r port.Repos) error {
		return r.Containers().Put(context.Background(), ledger.Container{ID: twin})
	})
	if err != nil {
		t.Fatal(err)
	}
	v := view.New(uow)
	if _, err := v.Tree(context.Background(), ledger.ContainerID(string(cid)[:12])); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Tree: err = %v, want ErrInvalid", err)
	}
	if _, err := v.Entries(context.Background(), ledger.Query{Container: ledger.ContainerID(string(cid)[:12])}); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Entries: err = %v, want ErrInvalid", err)
	}
}

// TestExactContainerIDWinsOverAPrefixMatch stores an ID that is a prefix
// of another stored one: asked for exactly, it is the answer.
func TestExactContainerIDWinsOverAPrefixMatch(t *testing.T) {
	uow := porttest.NewStore()
	seed(t, uow)
	longer := cid + "0"
	err := uow.Do(context.Background(), func(r port.Repos) error {
		return r.Processes().Upsert(context.Background(), []ledger.Process{{ExecID: "other", Container: longer, Binary: "/bin/other"}})
	})
	if err != nil {
		t.Fatal(err)
	}
	v := view.New(uow)
	for asked, binary := range map[ledger.ContainerID]string{cid: "/usr/bin/node", longer: "/bin/other"} {
		tree, err := v.Tree(context.Background(), asked)
		if err != nil || len(tree.Roots) != 1 || tree.Roots[0].Process.Binary != binary {
			t.Errorf("Tree(%s) = %+v, %v, want the tree of %s", asked, tree.Roots, err, binary)
		}
	}
	page, err := v.Entries(context.Background(), ledger.Query{Container: cid})
	if err != nil || len(page.Entries) != 5 {
		t.Errorf("Entries(container=%s) = %d entries, %v; want the seeded 5", cid, len(page.Entries), err)
	}
}

// TestEntriesOfAContainerKnownOnlyFromEntries covers a ledger written before
// every event recorded its process: the container is in no process row.
func TestEntriesOfAContainerKnownOnlyFromEntries(t *testing.T) {
	uow := porttest.NewStore()
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "k", Container: cid, Hook: "h", At: base})
	err := uow.Do(context.Background(), func(r port.Repos) error {
		return porttest.AddEntries(context.Background(), r.Entries(), e)
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := view.New(uow).Entries(context.Background(), ledger.Query{Container: ledger.ContainerID(string(cid)[:12])})
	if err != nil || len(page.Entries) != 1 {
		t.Fatalf("entries = %d, %v; want the one kprobe", len(page.Entries), err)
	}
}
