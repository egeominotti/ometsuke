package cases_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type observedEvidenceStore struct {
	port.UnitOfWork
	lookups int
}

func (s *observedEvidenceStore) Read(ctx context.Context, f func(port.Repos) error) error {
	return s.UnitOfWork.Read(ctx, func(r port.Repos) error { return f(observedEvidenceRepos{r, s}) })
}

type observedEvidenceRepos struct {
	port.Repos
	store *observedEvidenceStore
}

func (r observedEvidenceRepos) Cases() port.CaseRepository {
	return observedEvidenceCases{r.Repos.Cases(), r.store}
}

type observedEvidenceCases struct {
	port.CaseRepository
	store *observedEvidenceStore
}

func (r observedEvidenceCases) WithEvidence(ctx context.Context, id ledger.EntryID) (casework.Case, error) {
	r.store.lookups++
	return r.CaseRepository.WithEvidence(ctx, id)
}

func (r observedEvidenceCases) NewestIDWithProcessEvidence(ctx context.Context, process ledger.ExecID) (int, error) {
	r.store.lookups++
	return r.CaseRepository.NewestIDWithProcessEvidence(ctx, process)
}

func TestProcessInsightAvoidsIndividualCitationLookups(t *testing.T) {
	f := newExplanationRig(t, nil, 0)
	store := &observedEvidenceStore{UnitOfWork: f.u}
	ctx := t.Context()
	if err := store.Do(ctx, func(r port.Repos) error {
		for i := range 512 {
			id := ledger.EntryID(fmt.Sprintf("uncited-%03d", i))
			_, err := r.Entries().Add(ctx, ledger.Entry{ID: id, Process: ledger.ProcessRef{ExecID: "proc"}})
			if err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s := cases.New(store, nil, "test", nil)
	if got, err := s.ProcessInsight(ctx, "proc"); err != nil || got.Case != f.id {
		t.Fatalf("case = %d, err = %v", got.Case, err)
	}
	if n := store.lookups; n != 1 {
		t.Fatalf("made %d citation lookups for one process; want one", n)
	}
}
