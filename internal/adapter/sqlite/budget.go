package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type budgetRepo struct{ tx querier }

func (r budgetRepo) Day(ctx context.Context, date string) (budget.Micros, error) {
	if err := budget.CheckDate(date); err != nil {
		return 0, err
	}
	var spent int64
	// SQLite promoted an overflowing integer sum to REAL in older databases.
	err := r.tx.QueryRowContext(ctx, `SELECT min(spent, ?) FROM budget_days WHERE date = ?`, int64(math.MaxInt64), date).Scan(&spent)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read the spending of %s: %w", date, err)
	}
	return budget.Micros(spent), nil
}

func (r budgetRepo) Add(ctx context.Context, date string, cost budget.Micros) error {
	if err := budget.CheckDate(date); err != nil {
		return err
	}
	if cost < 0 {
		return fmt.Errorf("add %d micros: %w", cost, errs.ErrInvalid)
	}
	if _, err := r.tx.ExecContext(ctx,
		`INSERT INTO budget_days (date, spent) VALUES (?, ?)
		 ON CONFLICT (date) DO UPDATE SET spent = min(spent, ? - excluded.spent) + excluded.spent`,
		date, int64(cost), int64(math.MaxInt64)); err != nil {
		return fmt.Errorf("add to the spending of %s: %w", date, err)
	}
	return nil
}
