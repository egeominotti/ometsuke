package sqlite

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

type lossRepo struct{ tx querier }

func (r lossRepo) Add(ctx context.Context, e health.LossEvent) error {
	// SQLite's integers are signed; a counter never comes near the bound,
	// and one past it is kept at the bound rather than refused.
	lost := int64(min(e.Lost, math.MaxInt64))
	if _, err := r.tx.ExecContext(ctx, `INSERT INTO loss_events (at, stage, lost) VALUES (?, ?, ?)`,
		nanos(e.At), string(e.Stage), lost); err != nil {
		return fmt.Errorf("add a loss of %s: %w", e.Stage, err)
	}
	return nil
}

func (r lossRepo) Since(ctx context.Context, from time.Time) ([]health.LossEvent, error) {
	rows, err := r.tx.QueryContext(ctx, `SELECT at, stage, lost FROM loss_events WHERE at >= ? ORDER BY at, seq`, nanos(from))
	if err != nil {
		return nil, fmt.Errorf("list losses: %w", err)
	}
	defer rows.Close()
	var out []health.LossEvent
	for rows.Next() {
		var (
			at, lost int64
			stage    string
		)
		if err := rows.Scan(&at, &stage, &lost); err != nil {
			return nil, fmt.Errorf("read a loss: %w", err)
		}
		out = append(out, health.LossEvent{At: fromNanos(at), Stage: health.Stage(stage), Lost: uint64(max(lost, 0))})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list losses: %w", err)
	}
	return out, nil
}
