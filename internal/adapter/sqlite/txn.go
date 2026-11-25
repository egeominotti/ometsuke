package sqlite

import (
	"context"
	"database/sql"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// querier is the part of *sql.Tx the repositories use.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// txn is a querier that prepares each statement once per transaction, on
// its first use: a batch of entries runs the same few statements hundreds
// of times, and a lineage walk the same lookup up to 32 times. The
// statements close with the transaction.
type txn struct {
	tx    *sql.Tx
	stmts map[string]*sql.Stmt
}

func newTxn(tx *sql.Tx) *txn { return &txn{tx: tx, stmts: map[string]*sql.Stmt{}} }

func (t *txn) prepare(ctx context.Context, query string) (*sql.Stmt, error) {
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
	st, err := t.prepare(ctx, query)
	if err != nil {
		return nil, err
	}
	return st.QueryContext(ctx, args...)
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
