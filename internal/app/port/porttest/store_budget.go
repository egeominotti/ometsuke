package porttest

import (
	"context"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type budgetRepo repos

func (r budgetRepo) Day(_ context.Context, date string) (budget.Micros, error) {
	if err := budget.CheckDate(date); err != nil {
		return 0, err
	}
	return r.d.budget[date], nil
}

func (r budgetRepo) Add(_ context.Context, date string, cost budget.Micros) error {
	if r.readOnly {
		return errReadOnly
	}
	if err := budget.CheckDate(date); err != nil {
		return err
	}
	if cost < 0 {
		return fmt.Errorf("add %d micros: %w", cost, errs.ErrInvalid)
	}
	r.d.budget[date] = r.d.budget[date].Plus(cost)
	return nil
}
