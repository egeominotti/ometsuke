package budget_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestCost(t *testing.T) {
	tests := []struct {
		name  string
		price budget.Price
		usage budget.Usage
		want  budget.Micros
	}{
		{"a million input tokens of a judge", budget.Price{InputPerMTok: 42_000}, budget.Usage{InputTokens: 1_000_000}, 42_000},
		{"one token is rounded up to one micro", budget.Price{InputPerMTok: 42_000}, budget.Usage{InputTokens: 1}, 1},
		{"nothing used costs nothing", budget.Price{InputPerMTok: 42_000}, budget.Usage{}, 0},
		{"output is priced too", budget.Price{InputPerMTok: 4_000_000, OutputPerMTok: 20_000_000}, budget.Usage{InputTokens: 1_000, OutputTokens: 500}, 14_000},
		{"output of a judge is free", budget.Price{InputPerMTok: 42_000}, budget.Usage{OutputTokens: 1_000_000}, 0},
		{"negative counts count as none", budget.Price{InputPerMTok: 42_000}, budget.Usage{InputTokens: -5}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.price.Cost(tt.usage); got != tt.want {
				t.Errorf("Cost = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestEstimate(t *testing.T) {
	for chars, want := range map[int]int64{10: 4, 9: 3, 1: 1, 0: 0, -3: 0} {
		u := budget.Estimate(chars)
		if u.InputTokens != want || u.OutputTokens != 0 || !u.Estimated {
			t.Errorf("Estimate(%d) = %+v, want %d input tokens, estimated", chars, u, want)
		}
	}
}

func TestReserve(t *testing.T) {
	d := budget.Day{Date: "2026-11-25", Cap: 1_000_000, Spent: 600_000}
	if err := d.Reserve(100_000, 300_000); err != nil {
		t.Errorf("Reserve at exactly the cap = %v, want nil", err)
	}
	if err := d.Reserve(100_000, 300_001); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Errorf("Reserve one micro over the cap = %v, want errs.ErrBudgetExhausted", err)
	}
	if err := (budget.Day{Date: "2026-11-25"}).Reserve(0, 0); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Errorf("Reserve with a cap of 0 = %v, want errs.ErrBudgetExhausted", err)
	}
	if err := d.Reserve(0, -1); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Reserve of a negative cost = %v, want errs.ErrInvalid", err)
	}
}

func TestPercent(t *testing.T) {
	tests := []struct {
		day  budget.Day
		want int
	}{
		{budget.Day{Cap: 1_000_000, Spent: 120_000}, 12},
		{budget.Day{Cap: 1_000_000, Spent: 1}, 1},
		{budget.Day{Cap: 1_000_000}, 0},
		{budget.Day{}, 0},
		{budget.Day{Spent: 5}, 100},
		{budget.Day{Cap: 1_000_000, Spent: 1_040_000}, 104},
	}
	for _, tt := range tests {
		if got := tt.day.Percent(); got != tt.want {
			t.Errorf("%+v.Percent() = %d, want %d", tt.day, got, tt.want)
		}
	}
}

func TestDate(t *testing.T) {
	east := time.FixedZone("UTC+2", 2*60*60)
	if got := budget.DateOf(time.Date(2026, 11, 26, 1, 0, 0, 0, east)); got != "2026-11-25" {
		t.Errorf("DateOf 01:00 at UTC+2 = %q, want the UTC date 2026-11-25", got)
	}
	if err := budget.CheckDate("2026-11-25"); err != nil {
		t.Errorf("CheckDate of a date = %v", err)
	}
	for _, bad := range []string{"", "2026-11-5", "2026-13-01", "26-11-25", "2026-11-25T00:00:00Z", "2026-02-30"} {
		if err := budget.CheckDate(bad); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("CheckDate(%q) = %v, want errs.ErrInvalid", bad, err)
		}
	}
}
