package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type budgetRepo struct{ tx querier }

func (r budgetRepo) Day(ctx context.Context, date string) (budget.Micros, error) {
	if err := budget.CheckDate(date); err != nil {
		return 0, err
	}
	var spent int64
	err := r.tx.QueryRowContext(ctx, `SELECT spent FROM budget_days WHERE date = ?`, date).Scan(&spent)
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
		 ON CONFLICT (date) DO UPDATE SET spent = spent + excluded.spent`, date, int64(cost)); err != nil {
		return fmt.Errorf("add to the spending of %s: %w", date, err)
	}
	return nil
}
