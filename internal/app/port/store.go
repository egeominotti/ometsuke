package port

import (
	"context"
	"iter"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// UnitOfWork runs units of work against the repositories. The Repos a
// unit of work hands to fn belongs to the goroutine fn runs on, and only
// until fn returns.
//
// A Read may run inside a Read or a Do, and a Do inside a Read. A nested
// Read takes an independent reader and sees committed state. A store with
// a finite pool may return errs.ErrUnavailable while all readers are in use.
// Operations sharing a snapshot should use the Repos already supplied.
// A Do must not run inside a Do: changes
// are made one Do at a time, so the inner Do waits for the outer one,
// which waits for it. The inner Do ends only when its ctx does, with ctx's
// error and without running its fn; with a ctx that never ends it waits
// forever. fn receives no context of the store's, so a store cannot tell a
// nested Do from one on another goroutine and refuse it at once.
type UnitOfWork interface {
	// Do runs fn as one atomic change: when fn returns an error nothing it
	// did is kept, and Do returns that error. Changes are made one Do at a
	// time: a Do waits for the one in progress, and gives up with ctx's
	// error when ctx ends while it waits.
	Do(ctx context.Context, fn func(Repos) error) error
	// Read runs fn as a read-only unit of work and returns fn's error. All
	// that fn reads comes from one state of the store: what the Do calls
	// committed before its first read, and nothing committed while it runs.
	// Readers are not held up by writes: a Read does not wait for a Do to
	// finish, except that a store may hold new reads back for a moment to
	// keep its log short, and then a Read waits at most for the Do in
	// progress, within a bound the store sets. It gives up when ctx ends
	// while it waits. A write inside it fails and nothing is kept.
	Read(ctx context.Context, fn func(Repos) error) error
}

// Repos gives access to the repositories inside a UnitOfWork.
type Repos interface {
	Egress() EgressRepository
	Alerts() AlertRepository
	Explanations() ExplanationRepository
	Cases() CaseRepository
	Evaluations() EvaluationRepository
	Entries() EntryRepository
	Processes() ProcessRepository
	Containers() ContainerRepository
	Settings() SettingsRepository
	Loss() LossRepository
	Audit() AuditLog
	Budget() BudgetRepository
	Policies() PolicyRepository
	Proposals() ProposalRepository
}

// AuditLog is append-only: it has no update and no delete. A record is
// appended in the same unit of work as the change it records, so a change
// that is not kept leaves no record, and a record is never kept without
// its change.
type AuditLog interface {
	// Append stores r and returns it with its ID, which rises with every
	// record and is never used twice. A record without a time, an actor,
	// a verdict, an action or a source is errs.ErrInvalid.
	Append(ctx context.Context, r audit.Record) (audit.Record, error)
	// Newest returns at most limit records, newest first by (At, ID). A
	// limit below 1 is errs.ErrInvalid.
	Newest(ctx context.Context, limit int) ([]audit.Record, error)
	// LastID returns the highest committed record ID, or zero for an empty log.
	LastID(ctx context.Context) (int64, error)
	// ExportPage returns at most limit records with ID <= through, oldest
	// first by (At, ID), starting strictly after the given record. Pass nil
	// for the first page. The append-only log keeps this range stable.
	ExportPage(ctx context.Context, through int64, after *audit.Record, limit int) ([]audit.Record, error)
	// All yields every record, oldest first by (At, ID), without holding
	// them all at once; a failure is yielded once and ends it. It must be
	// consumed inside the unit of work that asked for it.
	All(ctx context.Context) iter.Seq2[audit.Record, error]
}

// LossRepository keeps each rise of a stage's lost counter that the health
// sampler saw, so that what was lost, and when, outlives a restart.
type LossRepository interface {
	// Add stores e.
	Add(ctx context.Context, e health.LossEvent) error
	// Since returns the events with At at or after from, oldest first by At
	// and then in the order they were added.
	Since(ctx context.Context, from time.Time) ([]health.LossEvent, error)
	// Totals returns, for each stage in [from, until), the sum lost (capped
	// at health.MaxLossCount) and the newest At. A zero until sets no upper
	// bound. It returns one row per stage, in no particular order.
	Totals(ctx context.Context, from, until time.Time) ([]health.LossTotal, error)
	// Prune removes the events with At before before, and returns how many.
	Prune(ctx context.Context, before time.Time) (int, error)
}

// BudgetRepository keeps what the judges and the model cost, per UTC day.
// A date is written as budget.DateOf writes it; any other date, or a
// negative cost, is errs.ErrInvalid.
type BudgetRepository interface {
	// RecordCall updates attempts and settlement by ID, preserving the initial start and model provenance.
	RecordCall(context.Context, budget.Call) error
	InterruptCalls(context.Context) error
	PruneCalls(context.Context, time.Time) error
	Calls(ctx context.Context, from, until time.Time, filter budget.CallKey) (budget.UsageReport, error)
	// Day returns what was spent on date, 0 for a day without spending.
	Day(ctx context.Context, date string) (spent budget.Micros, err error)
	// Add adds cost to what was spent on date, saturating like budget.Micros.Plus.
	Add(ctx context.Context, date string, cost budget.Micros) error
}

// SettingsRepository keeps the few values Ometsuke itself sets, such as the
// socket the first run connected to, by key.
type SettingsRepository interface {
	// Get returns the value stored under key, or errs.ErrNotFound.
	Get(ctx context.Context, key string) (string, error)
	// Put stores value under key, replacing any value stored there.
	Put(ctx context.Context, key, value string) error
}

// EntryRepository stores ledger entries.
type EntryRepository interface {
	// Add stores e unless an entry with its ID is already stored, and
	// reports whether it stored it.
	Add(ctx context.Context, e ledger.Entry) (bool, error)
	// Get returns the entry with the given ID, or errs.ErrNotFound.
	Get(ctx context.Context, id ledger.EntryID) (ledger.Entry, error)
	// List expects a normalized query and returns its page, newest first by
	// (At, ID).
	List(ctx context.Context, q ledger.Query) (ledger.Page, error)
	// Density counts the entries with w.From <= At < w.Until per bucket and
	// severity. A window without a step or buckets is errs.ErrInvalid.
	Density(ctx context.Context, w ledger.DensityWindow) (ledger.Density, error)
}

// ProcessRepository stores processes keyed by exec ID.
type ProcessRepository interface {
	// Upsert merges each process into the stored one with ledger.Process.Merge.
	Upsert(ctx context.Context, ps []ledger.Process) error
	// Get returns the process with the given exec ID, or errs.ErrNotFound.
	Get(ctx context.Context, id ledger.ExecID) (ledger.Process, error)
	// ByContainer returns at most limit processes of the container, the most
	// recently started, newest first by (Started, ExecID); an unknown start
	// counts as the oldest. A limit below 1 is errs.ErrInvalid.
	ByContainer(ctx context.Context, id ledger.ContainerID, limit int) ([]ledger.Process, error)
}

// ContainerRepository stores container descriptions.
type ContainerRepository interface {
	// Put stores c, replacing any container with the same ID.
	Put(ctx context.Context, c ledger.Container) error
	// Get returns the container with the given ID, or errs.ErrNotFound.
	Get(ctx context.Context, id ledger.ContainerID) (ledger.Container, error)
	// List returns every non-empty container ID carried by a stored process
	// or a stored container, with the name and image when known: the named
	// ones first by name, then the unnamed by ID.
	List(ctx context.Context) ([]ledger.Container, error)
	// Match returns, in ID order, at most limit distinct non-empty container
	// IDs carried by a stored entry, process or container that ref names
	// (ledger.NamesContainer). ref must come from ledger.ParseContainerRef;
	// any other ref (ledger.CheckContainerRef), or a limit below 1, is
	// errs.ErrInvalid.
	Match(ctx context.Context, ref ledger.ContainerID, limit int) ([]ledger.ContainerID, error)
}
