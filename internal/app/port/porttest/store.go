package porttest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync/atomic"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

// data is the whole state of the fake store.
type data struct {
	egress          map[string][]byte
	bindings        []string
	alerts          map[string]alert.Record
	calls           []budget.Call
	explanations    explanationData
	cases           map[int]casework.Case
	evals           map[evaluationKey]port.Evaluation
	judgments       []port.JudgmentRow
	drops           map[string]int
	entries         map[ledger.EntryID]ledger.Entry
	processes       map[ledger.ExecID]ledger.Process
	containers      map[ledger.ContainerID]ledger.Container
	settings        map[string]string
	loss            []health.LossEvent
	audit           []audit.Record // in the order appended, so by rising ID
	budget          map[string]budget.Micros
	policies        map[string]policy.Copy
	policyDrafts    map[string]proposal.PolicyDraft
	recommendations []proposal.CaseRecommendation
	nextRecID       int64
}

func (d data) clone() data {
	return data{
		egress: maps.Clone(d.egress), bindings: slices.Clone(d.bindings),
		alerts:       maps.Clone(d.alerts),
		calls:        slices.Clone(d.calls),
		explanations: d.explanations.clone(),
		cases:        maps.Clone(d.cases), evals: maps.Clone(d.evals), judgments: slices.Clip(d.judgments), drops: maps.Clone(d.drops),
		entries:         maps.Clone(d.entries),
		processes:       maps.Clone(d.processes),
		containers:      maps.Clone(d.containers),
		settings:        maps.Clone(d.settings),
		loss:            slices.Clone(d.loss),
		audit:           slices.Clone(d.audit),
		policies:        maps.Clone(d.policies),
		policyDrafts:    maps.Clone(d.policyDrafts),
		recommendations: slices.Clone(d.recommendations),
		nextRecID:       d.nextRecID,
		budget:          maps.Clone(d.budget),
	}
}

// store is an in-memory port.UnitOfWork. The committed state is never
// changed in place: a Do replaces it with a changed copy, so a Read can keep
// reading the state it started on without a lock. The copy costs time and
// memory in the size of the whole state on every Do, which is fine for the
// few hundred items a test holds and is why the fake is not a cache.
type store struct {
	writer    chan struct{} // holds a token while a Do runs: one Do at a time
	committed atomic.Pointer[data]
}

// NewStore returns an empty in-memory store. Do works on a copy of the state
// and keeps it only when the function succeeds, so a failed Do leaves nothing
// behind; Read reads the committed state of when it starts and refuses
// writes. Like a database transaction, both refuse to start on a context
// that has already ended, and a Do gives up when its context ends while it
// waits for the Do in progress.
func NewStore() port.UnitOfWork {
	s := &store{writer: make(chan struct{}, 1)}
	s.committed.Store(&data{
		egress:       map[string][]byte{},
		alerts:       map[string]alert.Record{},
		explanations: newExplanationData(),
		cases:        map[int]casework.Case{}, evals: map[evaluationKey]port.Evaluation{}, drops: map[string]int{},
		entries:      map[ledger.EntryID]ledger.Entry{},
		processes:    map[ledger.ExecID]ledger.Process{},
		containers:   map[ledger.ContainerID]ledger.Container{},
		settings:     map[string]string{},
		policies:     map[string]policy.Copy{},
		policyDrafts: map[string]proposal.PolicyDraft{},
		budget:       map[string]budget.Micros{},
	})
	return s
}

func (s *store) Do(ctx context.Context, fn func(port.Repos) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case s.writer <- struct{}{}:
	case <-ctx.Done():
		return fmt.Errorf("wait for the Do in progress (a Do inside a Do waits for itself): %w", ctx.Err())
	}
	defer func() { <-s.writer }()
	work := s.committed.Load().clone()
	if err := fn(repos{d: &work}); err != nil {
		return err
	}
	s.committed.Store(&work)
	return nil
}

func (s *store) Read(ctx context.Context, fn func(port.Repos) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(repos{d: s.committed.Load(), readOnly: true})
}

// errReadOnly is the failure of a write inside Read.
var errReadOnly = errors.New("write inside a read-only unit of work")

type repos struct {
	d        *data
	readOnly bool
}

func (r repos) Entries() port.EntryRepository        { return entryRepo(r) }
func (r repos) Processes() port.ProcessRepository    { return processRepo(r) }
func (r repos) Containers() port.ContainerRepository { return containerRepo(r) }
func (r repos) Settings() port.SettingsRepository    { return settingsRepo(r) }
func (r repos) Loss() port.LossRepository            { return lossRepo(r) }
func (r repos) Audit() port.AuditLog                 { return auditLog(r) }
func (r repos) Budget() port.BudgetRepository        { return budgetRepo(r) }

func (r repos) Policies() port.PolicyRepository        { return policyRepo(r) }
func (r repos) Proposals() port.ProposalRepository     { return proposalRepo(r) }
func (r repos) Cases() port.CaseRepository             { return caseRepo(r) }
func (r repos) Evaluations() port.EvaluationRepository { return evaluationRepo(r) }

func (r repos) Explanations() port.ExplanationRepository { return explanationRepo(r) }

func (r repos) Alerts() port.AlertRepository { return alertRepo(r) }

func (r repos) Egress() port.EgressRepository { return egressRepo(r) }
