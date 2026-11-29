package porttest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// RunStoreContract checks that the stores open returns satisfy the port.UnitOfWork
// contract. Each subtest gets a fresh store from open.
func RunStoreContract(t *testing.T, open func(*testing.T) port.UnitOfWork) {
	t.Helper()
	for _, c := range append([]struct {
		name string
		run  func(*testing.T, port.UnitOfWork)
	}{
		{"AlertOutbox", alertOutbox},
		{"AlertChannelReceipts", alertChannelReceipts},
		{"AlertEmailHandoff", alertEmailHandoff},
		{"EgressRoundTrip", egressRoundTrip},
		{"AlertPeer", alertPeer},
		{"AddIgnoresDuplicates", addIgnoresDuplicates},
		{"ListNewestFirstAndPaginates", listPaginates},
		{"ListFilters", listFilters},
		{"ExplanationRoundTrip", explanationRoundTrip},
		{"GraphReadings", graphReadings},
		{"RecordedProbability", recordedProbability},
		{"CaseRoutesByRevision", caseRoutesByRevision}, {"CaseLifecycle", caseLifecycle}, {"EvaluationTotals", evaluationTotals},
		{"NewestCaseWithProcessEvidence", newestCaseWithProcessEvidence},
		{"GetMissingIsNotFound", getMissingIsNotFound},
		{"ListRejectsNonPositiveLimit", listRejectsNonPositiveLimit},
		{"DoRefusesADoneContext", doRefusesADoneContext},
		{"RoundTrip", roundTrip},
		{"RoundTripAbsent", roundTripAbsent},
		{"UpsertMergesExit", upsertMergesExit},
		{"UpsertClosesReplacedImage", upsertClosesReplacedImage},
		{"UpsertKprobeOnlyContainer", upsertKprobeOnlyContainer},
		{"UpsertExitFirst", upsertExitFirst},
		{"ByContainer", byContainer},
		{"ContainersPutGet", containersPutGet},
		{"RollbackOnError", rollbackOnError},
		{"PolicyCopiesRoundTrip", policyCopiesRoundTrip},
		{"ProposalsRoundTrip", proposalsRoundTrip},
		{"DensityCountsBySeverity", densityCountsBySeverity},
		{"DensityTrailingBoundaries", densityTrailingBoundaries},
		{"DensityOfEmptyStore", densityOfEmptyStore},
		{"DensityRejectsEmptyWindow", densityRejectsEmptyWindow},
		{"ContainersList", containersList},
		{"ContainersMatch", containersMatch},
	}, slices.Concat(readCases, settingsCases, lossCases, auditCases, budgetCases)...) {
		t.Run(c.name, func(t *testing.T) { c.run(t, open(t)) })
	}
}

// do runs fn in a unit of work and fails the test on error.
func do(t *testing.T, u port.UnitOfWork, fn func(ctx context.Context, r port.Repos) error) {
	t.Helper()
	ctx := context.Background()
	if err := u.Do(ctx, func(r port.Repos) error { return fn(ctx, r) }); err != nil {
		t.Fatalf("Do: %v", err)
	}
}

// list normalizes q and lists it.
func list(t *testing.T, u port.UnitOfWork, q ledger.Query) ledger.Page {
	t.Helper()
	q, err := q.Normalized()
	if err != nil {
		t.Fatalf("Normalized: %v", err)
	}
	var page ledger.Page
	do(t, u, func(ctx context.Context, r port.Repos) (err error) {
		page, err = r.Entries().List(ctx, q)
		return err
	})
	return page
}

func ids(es []ledger.Entry) []ledger.EntryID {
	out := make([]ledger.EntryID, len(es))
	for i, e := range es {
		out[i] = e.ID
	}
	return out
}

func sortedIDs(es []ledger.Entry) []ledger.EntryID {
	out := ids(es)
	slices.Sort(out)
	return out
}

var epoch = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func addIgnoresDuplicates(t *testing.T, u port.UnitOfWork) {
	e := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/bin/ls", At: epoch})
	for i, want := range []bool{true, false} {
		do(t, u, func(ctx context.Context, r port.Repos) error {
			inserted, err := r.Entries().Add(ctx, e)
			if err == nil && inserted != want {
				t.Errorf("add %d: inserted = %v, want %v", i+1, inserted, want)
			}
			return err
		})
	}
	if got := list(t, u, ledger.Query{}).Entries; len(got) != 1 || got[0].ID != e.ID {
		t.Fatalf("List = %v, want just %s", ids(got), e.ID)
	}
}

func listPaginates(t *testing.T, u port.UnitOfWork) {
	var all []ledger.Entry
	for i, exec := range []ledger.ExecID{"a", "b", "c", "d", "e"} {
		at := epoch.Add(time.Duration(i/2) * time.Second) // pairs share an At
		all = append(all, MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: exec, At: at}))
	}
	do(t, u, func(ctx context.Context, r port.Repos) error { return AddEntries(ctx, r.Entries(), all...) })

	want := slices.Clone(all)
	slices.SortFunc(want, func(a, b ledger.Entry) int {
		if c := b.At.Compare(a.At); c != 0 {
			return c
		}
		return -slices.Compare([]byte(a.ID), []byte(b.ID))
	})
	var got []ledger.Entry
	var sizes []int
	q := ledger.Query{Limit: 2}
	for range 5 {
		page := list(t, u, q)
		got = append(got, page.Entries...)
		sizes = append(sizes, len(page.Entries))
		if page.Next == nil {
			break
		}
		q.Before = page.Next
	}
	if !slices.Equal(sizes, []int{2, 2, 1}) {
		t.Fatalf("page sizes = %v, want [2 2 1]", sizes)
	}
	if !slices.Equal(ids(got), ids(want)) {
		t.Fatalf("order = %v, want %v", ids(got), ids(want))
	}
	if last := list(t, u, ledger.Query{Limit: 5}); last.Next != nil {
		t.Fatalf("Next = %v on a page holding everything, want nil", last.Next)
	}
}

func listFilters(t *testing.T, u port.UnitOfWork) {
	exec := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", Container: "c1", At: epoch})
	hi := MakeEntry(t, Spec{Kind: ledger.KindKprobe, Exec: "e1", Container: "c1", Hook: "h", Policy: "p1",
		Tags: []string{"severity:high"}, At: epoch.Add(time.Second)})
	med := MakeEntry(t, Spec{Kind: ledger.KindLSM, Exec: "e2", Container: "c2", Hook: "h", Policy: "p2",
		Tags: []string{"severity:medium"}, At: epoch.Add(2 * time.Second)})
	exit := MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "e2", Container: "c2", At: epoch.Add(3 * time.Second)})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		return AddEntries(ctx, r.Entries(), exec, hi, med, exit)
	})

	for _, c := range []struct {
		name string
		q    ledger.Query
		want []ledger.Entry
	}{
		{"kinds", ledger.Query{Kinds: []ledger.Kind{ledger.KindExec, ledger.KindExit}}, []ledger.Entry{exec, exit}},
		{"severity", ledger.Query{MinSeverity: ledger.SeverityMedium}, []ledger.Entry{hi, med}},
		{"container", ledger.Query{Container: "c2"}, []ledger.Entry{med, exit}},
		{"time window", ledger.Query{From: hi.At, Until: exit.At}, []ledger.Entry{hi, med}},
		{"policy", ledger.Query{Policy: "p1"}, []ledger.Entry{hi}},
	} {
		got := list(t, u, c.q).Entries
		if !slices.Equal(sortedIDs(got), sortedIDs(c.want)) {
			t.Errorf("%s: got %v, want %v", c.name, ids(got), ids(c.want))
		}
	}
}

func getMissingIsNotFound(t *testing.T, u port.UnitOfWork) {
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if _, err := r.Entries().Get(ctx, "nope"); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("Entries().Get = %v, want ErrNotFound", err)
		}
		if _, err := r.Processes().Get(ctx, "nope"); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("Processes().Get = %v, want ErrNotFound", err)
		}
		if _, err := r.Containers().Get(ctx, "nope"); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("Containers().Get = %v, want ErrNotFound", err)
		}
		return nil
	})
}

// listRejectsNonPositiveLimit checks that List, which expects a normalized
// query, refuses a limit below 1 instead of choosing one.
func listRejectsNonPositiveLimit(t *testing.T, u port.UnitOfWork) {
	for _, limit := range []int{0, -1} {
		err := u.Do(context.Background(), func(r port.Repos) error {
			_, err := r.Entries().List(context.Background(), ledger.Query{Limit: limit})
			return err
		})
		if !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("List with limit %d = %v, want ErrInvalid", limit, err)
		}
	}
}

// doRefusesADoneContext checks that Do, like a database transaction, does not
// start on a context that has already ended.
func doRefusesADoneContext(t *testing.T, u port.UnitOfWork) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ran := false
	err := u.Do(ctx, func(port.Repos) error { ran = true; return nil })
	if !errors.Is(err, context.Canceled) || ran {
		t.Errorf("Do on a done context = %v, ran %v; want context.Canceled without running", err, ran)
	}
}
