package decide

import (
	"fmt"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"testing"
	"time"
)

func TestOldSessionIsFoundInALargeContainer(t *testing.T) {
	at := time.Now()
	makeEntry := func(id, par ledger.ExecID, node string) ledger.Entry {
		e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: id, Parent: par, Container: "web", At: at.Add(-time.Second)})
		e.Node = node
		return e
	}
	origin := makeEntry("exec", "shell", "mine")
	origin.At = at
	sibling := makeEntry("copy", "shell", "mine")
	foreign := makeEntry("other-host", "shell", "another")
	ps := ledger.ProcessUpdates([]ledger.Entry{sibling, origin, foreign})
	ps = append(ps, ledger.Process{ExecID: "shell", Container: "web"})
	for i := range 10001 {
		ps = append(ps, ledger.Process{ExecID: ledger.ExecID(fmt.Sprint(i)), Container: "web", Started: at.Add(time.Hour)})
	}
	ctx := t.Context()
	store := porttest.NewStore()
	if err := store.Do(ctx, func(r port.Repos) error {
		if err := r.Processes().Upsert(ctx, ps); err != nil {
			return err
		}
		return porttest.AddEntries(ctx, r.Entries(), sibling, origin, foreign)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Read(ctx, func(r port.Repos) error {
		f, err := evidence(ctx, r, origin, &program{evidence: decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 40}})
		if err != nil {
			return err
		}
		if len(f.Entries) != 2 || f.Entries[0].ID != sibling.ID || f.Entries[1].ID != origin.ID {
			t.Fatalf("sibling/origin absent or another node included: %v", f.Entries)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
