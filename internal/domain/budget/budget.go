// Package budget prices what the judges and the language model use, and
// decides whether today's cap leaves room for one more call. Every amount
// is a whole number of millionths of a US dollar, so no sum ever rounds.
package budget

import (
	"fmt"
	"math"
	"math/bits"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Micros is an amount in millionths of a US dollar.
type Micros int64

// Plus is m + o, held at the most and the least Micros holds instead of
// wrapping around.
func (m Micros) Plus(o Micros) Micros {
	sum := m + o
	switch {
	case o > 0 && sum < m:
		return math.MaxInt64
	case o < 0 && sum > m:
		return math.MinInt64
	}
	return sum
}

// perMTok is the number of tokens a Price is quoted for.
const perMTok = 1_000_000

// dateLayout is the layout of a Day's Date.
const dateLayout = time.DateOnly

// Usage is what one call used. Estimated reports counts that were not read
// from the service's answer but estimated from the text sent.
type Usage struct {
	InputTokens, OutputTokens int64
	Estimated                 bool
	// Optional observations preserve the wire counts when the spending estimate differs.
	InputObservation, OutputObservation TokenCount
}

// Price is what a service charges per million input and output tokens.
type Price struct{ InputPerMTok, OutputPerMTok Micros }

// Cost is the price of u, rounded up to one micro so that spending is never
// undercounted. A negative count or price counts as none, so it never
// lowers the cost; a cost past what Micros holds is math.MaxInt64.
func (p Price) Cost(u Usage) Micros {
	inHi, inLo := bits.Mul64(uint64(max(u.InputTokens, 0)), uint64(max(p.InputPerMTok, 0)))
	outHi, outLo := bits.Mul64(uint64(max(u.OutputTokens, 0)), uint64(max(p.OutputPerMTok, 0)))
	// Each product is below 2^126, so the 128-bit sums cannot overflow.
	lo, carry := bits.Add64(inLo, outLo, 0)
	hi := inHi + outHi + carry
	lo, carry = bits.Add64(lo, perMTok-1, 0)
	hi += carry
	if hi >= perMTok { // the quotient would not fit in 64 bits
		return math.MaxInt64
	}
	q, _ := bits.Div64(hi, lo, perMTok)
	if q > math.MaxInt64 {
		return math.MaxInt64
	}
	return Micros(q)
}

// Estimate is the usage of sending chars characters when the service does
// not say: one input token per three characters, rounded up.
func Estimate(chars int) Usage {
	return Usage{InputTokens: (int64(max(chars, 0)) + 2) / 3, Estimated: true}
}

// Day is one UTC day's cap and what was spent on it. Date is "2026-11-25".
type Day struct {
	Date       string
	Cap, Spent Micros
}

// Reserve reports whether cost fits in what is left of the day once held,
// the amount reserved by calls still running, is set aside: it is
// errs.ErrBudgetExhausted when Spent + held + cost > Cap, and also when Cap
// is 0 or less, so a cap of 0 refuses even a call that costs nothing. A
// negative cost or hold is errs.ErrInvalid.
func (d Day) Reserve(held, cost Micros) error {
	if cost < 0 || held < 0 {
		return fmt.Errorf("reserve %d with %d held: %w", cost, held, errs.ErrInvalid)
	}
	// Subtract one amount at a time, each from what is left, so that no
	// sum of large amounts can wrap around.
	left := d.Cap - max(d.Spent, 0)
	if d.Cap <= 0 || left < 0 || held > left || cost > left-held {
		return fmt.Errorf("%s: %d of %d micros spent, %d held, %d asked: %w",
			d.Date, d.Spent, d.Cap, held, cost, errs.ErrBudgetExhausted)
	}
	return nil
}

// Percent is Spent as a percentage of Cap, rounded up so that any spending
// shows: 1 micro of a million is 1. It is 0 when nothing was spent, 100 when
// Cap is 0 and something was, and above 100 when a call cost more than it
// reserved.
func (d Day) Percent() int {
	switch {
	case d.Spent <= 0:
		return 0
	case d.Cap <= 0:
		return 100
	}
	hi, lo := bits.Mul64(uint64(d.Spent), 100)
	lo, carry := bits.Add64(lo, uint64(d.Cap)-1, 0)
	hi += carry
	if hi >= uint64(d.Cap) { // the quotient would not fit in 64 bits
		return math.MaxInt
	}
	q, _ := bits.Div64(hi, lo, uint64(d.Cap))
	return int(min(q, math.MaxInt))
}

// DateOf is the UTC date of t, as a Day's Date.
func DateOf(t time.Time) string { return t.UTC().Format(dateLayout) }

// CheckDate refuses, with errs.ErrInvalid, a date that is not a real day
// written as DateOf writes it.
func CheckDate(date string) error {
	t, err := time.Parse(dateLayout, date)
	if err != nil || t.Format(dateLayout) != date {
		return fmt.Errorf("date %q is not YYYY-MM-DD: %w", date, errs.ErrInvalid)
	}
	return nil
}
