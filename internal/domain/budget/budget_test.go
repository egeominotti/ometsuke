package budget_test

import (
	"errors"
	"math"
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
		{"a negative count lowers nothing", budget.Price{InputPerMTok: 1_000_000, OutputPerMTok: 1_000_000}, budget.Usage{InputTokens: 10, OutputTokens: -10}, 10},
		{"a negative price counts as none", budget.Price{InputPerMTok: -42_000, OutputPerMTok: 1_000_000}, budget.Usage{InputTokens: 1_000_000, OutputTokens: 1}, 1},
		{"a product past int64 saturates", budget.Price{InputPerMTok: 20_000_000}, budget.Usage{InputTokens: math.MaxInt64 / 2}, math.MaxInt64},
		{"a sum past int64 before the division is exact", budget.Price{InputPerMTok: 1 << 40, OutputPerMTok: 1 << 40}, budget.Usage{InputTokens: 1 << 22, OutputTokens: 1 << 22}, 9_223_372_036_855},
		{"the most tokens at the most price saturates", budget.Price{InputPerMTok: math.MaxInt64, OutputPerMTok: math.MaxInt64}, budget.Usage{InputTokens: math.MaxInt64, OutputTokens: math.MaxInt64}, math.MaxInt64},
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
	huge := budget.Day{Date: "2026-11-25", Cap: 1, Spent: math.MaxInt64}
	if err := huge.Reserve(math.MaxInt64, 1); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Errorf("Reserve with the most spent and held = %v, want errs.ErrBudgetExhausted", err)
	}
	if err := (budget.Day{Cap: 10}).Reserve(math.MaxInt64, math.MaxInt64); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Errorf("Reserve of the most with the most held = %v, want errs.ErrBudgetExhausted", err)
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
		{budget.Day{Cap: 1, Spent: math.MaxInt64}, math.MaxInt},
		{budget.Day{Cap: math.MaxInt64, Spent: math.MaxInt64 / 2}, 50},
	}
	for _, tt := range tests {
		if got := tt.day.Percent(); got != tt.want {
			t.Errorf("%+v.Percent() = %d, want %d", tt.day, got, tt.want)
		}
	}
}

func TestPlusSaturates(t *testing.T) {
	if got := budget.Micros(math.MaxInt64 - 1).Plus(5); got != math.MaxInt64 {
		t.Errorf("Plus past the most = %d, want math.MaxInt64", got)
	}
	if got := budget.Micros(2).Plus(3); got != 5 {
		t.Errorf("2 Plus 3 = %d", got)
	}
	if got := budget.Micros(2).Plus(-3); got != -1 {
		t.Errorf("2 Plus -3 = %d", got)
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
