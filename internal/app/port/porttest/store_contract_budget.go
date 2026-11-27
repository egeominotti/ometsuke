package porttest

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// budgetCases are the contract's cases for the BudgetRepository.
var budgetCases = []struct {
	name string
	run  func(*testing.T, port.UnitOfWork)
}{
	{"ModelUsageRange", modelUsageRange},
	{"ModelUsageLifecycle", modelUsageLifecycle},
	{"BudgetDayWithoutSpendingIsZero", budgetDayWithoutSpendingIsZero},
	{"BudgetAddAddsUp", budgetAddAddsUp},
	{"BudgetAddSaturates", budgetAddSaturates},
	{"BudgetDaysAreSeparate", budgetDaysAreSeparate},
	{"BudgetAddRefusesInvalid", budgetAddRefusesInvalid},
	{"BudgetAddInsideReadFails", budgetAddInsideReadFails},
	{"BudgetAddRollsBack", budgetAddRollsBack},
}

func spentOn(t *testing.T, u port.UnitOfWork, date string) budget.Micros {
	t.Helper()
	ctx := context.Background()
	var spent budget.Micros
	if err := u.Read(ctx, func(r port.Repos) (err error) {
		spent, err = r.Budget().Day(ctx, date)
		return err
	}); err != nil {
		t.Fatalf("Day(%q): %v", date, err)
	}
	return spent
}

func addSpent(t *testing.T, u port.UnitOfWork, date string, cost budget.Micros) {
	t.Helper()
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Budget().Add(ctx, date, cost) })
}

func budgetDayWithoutSpendingIsZero(t *testing.T, u port.UnitOfWork) {
	if got := spentOn(t, u, "2026-11-25"); got != 0 {
		t.Errorf("Day without spending = %d, want 0", got)
	}
}

func budgetAddAddsUp(t *testing.T, u port.UnitOfWork) {
	addSpent(t, u, "2026-11-25", 42_000)
	addSpent(t, u, "2026-11-25", 1)
	addSpent(t, u, "2026-11-25", 0)
	if got := spentOn(t, u, "2026-11-25"); got != 42_001 {
		t.Errorf("Day after adding 42,000, 1 and 0 = %d, want 42,001", got)
	}
}

func budgetDaysAreSeparate(t *testing.T, u port.UnitOfWork) {
	addSpent(t, u, "2026-11-25", 10)
	addSpent(t, u, "2026-11-26", 20)
	if a, b := spentOn(t, u, "2026-11-25"), spentOn(t, u, "2026-11-26"); a != 10 || b != 20 {
		t.Errorf("two days = %d and %d, want 10 and 20", a, b)
	}
}

func budgetAddSaturates(t *testing.T, u port.UnitOfWork) {
	const date = "2026-11-25"
	addSpent(t, u, date, 1)
	addSpent(t, u, date, math.MaxInt64)
	if got := spentOn(t, u, date); got != math.MaxInt64 {
		t.Fatalf("spending after an oversized charge = %d, want %d", got, int64(math.MaxInt64))
	}
}

func budgetAddRefusesInvalid(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	for _, c := range []struct {
		date string
		cost budget.Micros
	}{{"2026-11-25", -1}, {"25/11/2026", 1}, {"", 1}} {
		err := u.Do(ctx, func(r port.Repos) error { return r.Budget().Add(ctx, c.date, c.cost) })
		if !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Add(%q, %d) = %v, want errs.ErrInvalid", c.date, c.cost, err)
		}
	}
	err := u.Read(ctx, func(r port.Repos) error { _, err := r.Budget().Day(ctx, "nope"); return err })
	if !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Day of a malformed date = %v, want errs.ErrInvalid", err)
	}
	if got := spentOn(t, u, "2026-11-25"); got != 0 {
		t.Errorf("a refused Add was kept: %d", got)
	}
}

func budgetAddInsideReadFails(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	if err := u.Read(ctx, func(r port.Repos) error { return r.Budget().Add(ctx, "2026-11-25", 5) }); err == nil {
		t.Fatal("an Add inside a Read succeeded")
	}
	if got := spentOn(t, u, "2026-11-25"); got != 0 {
		t.Errorf("the Add inside a Read was kept: %d", got)
	}
}

func budgetAddRollsBack(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	boom := errors.New("boom")
	err := u.Do(ctx, func(r port.Repos) error {
		if err := r.Budget().Add(ctx, "2026-11-25", 5); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Do = %v, want boom", err)
	}
	if got := spentOn(t, u, "2026-11-25"); got != 0 {
		t.Errorf("the Add of a failed Do was kept: %d", got)
	}
}
