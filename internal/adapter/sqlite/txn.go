package sqlite

import (
	"context"
	"database/sql"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// querier is the part of *sql.Tx the repositories use.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// txn is a querier that prepares each statement of ExecContext and
// QueryRowContext once per transaction, on its first use: a batch of
// entries runs the same few statements hundreds of times, and a lineage
// walk the same lookup up to 32 times. The statements close with the
// transaction.
//
// One prepared statement runs one query at a time. A repository scans the
// row of QueryRowContext before it returns, so on the goroutine that runs
// the unit of work two runs of one statement never overlap. QueryContext
// is not cached: its rows stay open while the caller iterates, and a
// second run of the same text meanwhile would break the first (SQLite's
// "misuse", 21). The map is behind a lock, so a Repos used from another
// goroutine, which the port does not allow, cannot corrupt it.
type txn struct {
	tx      *sql.Tx
	mu      sync.Mutex
	stmts   map[string]*sql.Stmt
	density map[densityKey]int
}

func newTxn(tx *sql.Tx) *txn { return &txn{tx: tx, stmts: map[string]*sql.Stmt{}} }

func (t *txn) recordDensity(atNanos, severity int64) {
	t.mu.Lock()
	if t.density == nil {
		t.density = make(map[densityKey]int, 8)
	}
	t.density[densityKey{slot: densitySlot(atNanos), severity: severity}]++
	t.mu.Unlock()
}

func (t *txn) flushDensity(ctx context.Context) error {
	t.mu.Lock()
	pending := t.density
	if len(pending) == 0 {
		t.mu.Unlock()
		return nil
	}
	t.density = nil
	t.mu.Unlock()
	st, err := t.prepare(ctx, upsertDensitySlot)
	if err != nil {
		return err
	}
	for k, n := range pending {
		if _, err := st.ExecContext(ctx, k.slot, k.severity, n); err != nil {
			return err
		}
	}
	return nil
}

func (t *txn) prepare(ctx context.Context, query string) (*sql.Stmt, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if st, ok := t.stmts[query]; ok {
		return st, nil
	}
	st, err := t.tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	t.stmts[query] = st
	return st, nil
}

func (t *txn) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	st, err := t.prepare(ctx, query)
	if err != nil {
		return nil, err
	}
	return st.ExecContext(ctx, args...)
}

func (t *txn) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(ctx, query, args...)
}

// QueryRowContext reports a statement that does not prepare through the
// row, as *sql.Tx does, by running it unprepared.
func (t *txn) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	st, err := t.prepare(ctx, query)
	if err != nil {
		return t.tx.QueryRowContext(ctx, query, args...)
	}
	return st.QueryRowContext(ctx, args...)
}

type repos struct{ tx querier }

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
