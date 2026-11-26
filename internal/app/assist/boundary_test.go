package assist_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestPolicyQuestionKeepsUnmatchedBackslashPathsLocal(t *testing.T) {
	for _, question := range []string{`Watch C:\private\tenant\file`, `Observe \\server\private\customer`, `Watch /private/tenant/database and inspect C:\private\customer`} {
		m := &reader{claims: []casework.Claim{{Text: "Observe the file.", Refs: []int{1}}}}
		s, _ := observed(t, m)
		_, err := s.Ask(t.Context(), assist.Request{Section: "policies", Question: question, DraftPolicy: true})
		if !errors.Is(err, errs.ErrInvalid) || m.question != "" {
			t.Fatal("unmatched path reached the model")
		}
	}
}

func TestMultipleCitedCandidatesDoNotChooseAnArbitraryPolicy(t *testing.T) {
	s, _ := observed(t, &reader{claims: []casework.Claim{{Text: "Both programs could be monitored.", Refs: []int{2, 1}}}})
	out, err := s.Ask(t.Context(), assist.Request{Section: "policies", Question: "Which one should be monitored?", DraftPolicy: true})
	if !errors.Is(err, errs.ErrUnavailable) || out.Draft != nil {
		t.Fatal("an ambiguous recommendation selected a policy by citation order")
	}
}

func TestProcfsSupportsAProspectiveWatchWithoutReportingAnObservedStart(t *testing.T) {
	store := porttest.NewStore()
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "synthetic", Binary: "/opt/example", At: time.Now()})
	e.Gaps = []ledger.Gap{ledger.GapFromProcfs}
	if err := store.Do(t.Context(), func(r port.Repos) error { return porttest.AddEntries(t.Context(), r.Entries(), e) }); err != nil {
		t.Fatal(err)
	}
	m := &reader{claims: []casework.Claim{{Text: "Observe future connections.", Refs: []int{1}}}}
	s := assist.New(store, m, time.Now)
	out, err := s.Ask(t.Context(), assist.Request{Section: "policies", Question: "Suggest a TCP watch.", DraftPolicy: true})
	if err != nil || out.Draft == nil || !strings.Contains(m.brief.Document, "process snapshot") || strings.Contains(m.brief.Document, "1 recorded process starts") || strings.Contains(m.brief.Document, e.Process.Binary) {
		t.Fatal("snapshot was described as a witnessed start, or exposed its path")
	}
}

func TestGraphDropCountsUseTheirRecordedUTCDay(t *testing.T) {
	now := time.Date(2026, 11, 26, 16, 5, 0, 0, time.UTC)
	store := porttest.NewStore()
	if err := store.Do(t.Context(), func(r port.Repos) error {
		if err := r.Evaluations().Dropped(t.Context(), "2026-11-25", 6); err != nil {
			return err
		}
		return r.Evaluations().Dropped(t.Context(), "2026-11-26", 2)
	}); err != nil {
		t.Fatal(err)
	}
	m := &reader{claims: []casework.Claim{{Text: "The counter recorded losses.", Refs: []int{3}}}}
	s := assist.New(store, m, func() time.Time { return now })
	_, err := s.Ask(t.Context(), assist.Request{Section: "graphs", Question: "What was dropped?"})
	if err != nil || !strings.Contains(m.brief.Document, "2 evaluations were dropped") || !strings.Contains(m.brief.Document, "UTC") {
		t.Fatalf("drop count covered the wrong period: %q", m.brief.Document)
	}
}

func TestPolicyWatchOnlyConsidersTheLatestLedgerWindow(t *testing.T) {
	store := porttest.NewStore()
	now := time.Now()
	entries := []ledger.Entry{porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "older-worker", Binary: "/opt/older-worker", At: now})}
	for i := range 128 {
		entries = append(entries, porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExit, Exec: "other", At: now.Add(time.Duration(i+1) * time.Second)}))
	}
	if err := store.Do(t.Context(), func(r port.Repos) error { return porttest.AddEntries(t.Context(), r.Entries(), entries...) }); err != nil {
		t.Fatal(err)
	}
	m := &reader{claims: []casework.Claim{{Text: "Choose the candidate.", Refs: []int{1}}}}
	s := assist.New(store, m, time.Now)
	out, err := s.Ask(t.Context(), assist.Request{Section: "policies", DraftPolicy: true, Question: "Which executable should be watched?"})
	if !errors.Is(err, errs.ErrConflict) || out.Draft != nil || m.question != "" {
		t.Fatal("older candidate was selected despite a full recent window with no eligible event")
	}
}
