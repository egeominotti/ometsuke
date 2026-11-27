package sqlite

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const densitySlotNanos = int64(30 * time.Second)

const upsertDensitySlot = `INSERT INTO entry_density_30s (slot, severity, n) VALUES (?, ?, ?)
ON CONFLICT(slot, severity) DO UPDATE SET n = n + excluded.n`

const selectDensityRollup = `SELECT slot, severity, n FROM entry_density_30s WHERE slot >= ? AND slot < ?`

const selectDensityEntries = `SELECT at, severity FROM entries WHERE at >= ? AND at < ?`

type densityKey struct {
	slot     int64
	severity int64
}

func densitySlot(atNanos int64) int64 {
	if atNanos >= 0 {
		return atNanos / densitySlotNanos
	}
	return (atNanos - densitySlotNanos + 1) / densitySlotNanos
}

func densitySlotAligned(atNanos int64) bool {
	return atNanos%densitySlotNanos == 0
}

// Density counts the entries of the window per bucket and severity. When the
// step is a multiple of 30 seconds, aligned windows read only the 30-second
// rollup table; unaligned windows with steps of at least 1 minute combine
// interior rollup slots with narrow boundary scans on entries_at_severity.
func (r entryRepo) Density(ctx context.Context, w ledger.DensityWindow) (ledger.Density, error) {
	if w.Step <= 0 || w.Buckets <= 0 {
		return ledger.Density{}, fmt.Errorf("density window %+v: %w", w, errs.ErrInvalid)
	}
	if tw, ok := r.tx.(*txn); ok {
		if err := tw.flushDensity(ctx); err != nil {
			return ledger.Density{}, fmt.Errorf("density flush: %w", err)
		}
	}
	from := nanos(w.From)
	until := nanos(w.Until)
	step := int64(w.Step)
	d := ledger.NewDensity(w)
	if from >= until {
		return d, nil
	}
	safeBounds := from >= math.MinInt64+densitySlotNanos && until <= math.MaxInt64-densitySlotNanos
	if safeBounds && step >= densitySlotNanos && step%densitySlotNanos == 0 && densitySlotAligned(from) {
		if err := r.densityAligned(ctx, &d, w, from, until, step); err != nil {
			return ledger.Density{}, err
		}
		return d, nil
	}
	if safeBounds && step >= 2*densitySlotNanos {
		if err := r.densityHybrid(ctx, &d, w, from, until, step); err != nil {
			return ledger.Density{}, err
		}
		return d, nil
	}
	if err := r.densityRange(ctx, &d, from, until); err != nil {
		return ledger.Density{}, err
	}
	return d, nil
}

func (r entryRepo) densityAligned(ctx context.Context, d *ledger.Density, w ledger.DensityWindow, from, until, step int64) error {
	fromSlot := densitySlot(from)
	untilSlot := densitySlot(until)
	stepSlots := step / densitySlotNanos
	rows, err := r.tx.QueryContext(ctx, selectDensityRollup, fromSlot, untilSlot)
	if err != nil {
		return fmt.Errorf("density: %w", err)
	}
	defer rows.Close()
	var slot, severity int64
	var n int
	dest := [3]any{&slot, &severity, &n}
	for rows.Next() {
		if err := rows.Scan(dest[:]...); err != nil {
			return fmt.Errorf("density: %w", err)
		}
		bucket := (slot - fromSlot) / stepSlots
		d.Add(w.From.Add(time.Duration(bucket)*w.Step), ledger.Severity(severity), n)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("density: %w", err)
	}
	return nil
}

func (r entryRepo) densityHybrid(ctx context.Context, d *ledger.Density, w ledger.DensityWindow, from, until, step int64) error {
	firstSlot := densitySlot(from)
	lastSlot := densitySlot(until - 1)
	rows, err := r.tx.QueryContext(ctx, selectDensityRollup, firstSlot, lastSlot+1)
	if err != nil {
		return fmt.Errorf("density: %w", err)
	}
	defer rows.Close()
	var slot, severity int64
	var n int
	dest := [3]any{&slot, &severity, &n}
	for rows.Next() {
		if err := rows.Scan(dest[:]...); err != nil {
			return fmt.Errorf("density: %w", err)
		}
		start := slot * densitySlotNanos
		end := start + densitySlotNanos
		if start < from || end > until {
			continue
		}
		b0 := (start - from) / step
		b1 := (end - 1 - from) / step
		if b0 != b1 {
			continue
		}
		d.Add(w.From.Add(time.Duration(b0)*w.Step), ledger.Severity(severity), n)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("density: %w", err)
	}
	// Scan only the narrow 30-second slots that straddle a bucket edge.
	prevSlot := int64(math.MinInt64)
	for k := range w.Buckets + 1 {
		edge := from + int64(k)*step
		var s int64
		switch {
		case k == w.Buckets:
			if densitySlotAligned(until) {
				continue
			}
			s = densitySlot(until - 1)
		case k > 0 && densitySlotAligned(edge):
			continue
		default:
			if k == 0 && densitySlotAligned(from) {
				continue
			}
			s = densitySlot(edge)
		}
		if s == prevSlot {
			continue
		}
		prevSlot = s
		lo := max(from, s*densitySlotNanos)
		hi := min(until, (s+1)*densitySlotNanos)
		if err := r.densityRange(ctx, d, lo, hi); err != nil {
			return err
		}
	}
	return nil
}

func (r entryRepo) densityRange(ctx context.Context, d *ledger.Density, from, until int64) error {
	rows, err := r.tx.QueryContext(ctx, selectDensityEntries, from, until)
	if err != nil {
		return fmt.Errorf("density: %w", err)
	}
	defer rows.Close()
	var at, severity int64
	for rows.Next() {
		if err := rows.Scan(&at, &severity); err != nil {
			return fmt.Errorf("density: %w", err)
		}
		d.Add(fromNanos(at), ledger.Severity(severity), 1)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("density: %w", err)
	}
	return nil
}
