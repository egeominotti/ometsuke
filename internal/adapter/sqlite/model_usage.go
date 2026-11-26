package sqlite

import (
	"context"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

const callColumns = "call_key,started_at,duration_ms,duration_known,http_attempts,protocol,model,operation,outcome,input_tokens,input_source,output_tokens,output_source,estimated_cost_micros,cost_complete"

func (r budgetRepo) RecordCall(ctx context.Context, c budget.Call) error {
	_, err := r.tx.ExecContext(ctx, "INSERT INTO model_calls("+callColumns+") VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)"+
		` ON CONFLICT(call_key) DO UPDATE SET duration_ms=excluded.duration_ms,duration_known=excluded.duration_known,
		  http_attempts=excluded.http_attempts,outcome=excluded.outcome,input_tokens=excluded.input_tokens,
		  input_source=excluded.input_source,output_tokens=excluded.output_tokens,output_source=excluded.output_source,
		  estimated_cost_micros=excluded.estimated_cost_micros,cost_complete=excluded.cost_complete`,
		c.ID, nanos(c.StartedAt), c.DurationMS, c.DurationKnown, c.HTTPAttempts, c.Protocol, c.Model, c.Operation,
		c.Outcome, c.Input.Value, c.Input.Source, c.Output.Value, c.Output.Source, c.EstimatedCostMicros, c.CostComplete)
	return err
}

func (r budgetRepo) InterruptCalls(ctx context.Context) error {
	_, err := r.tx.ExecContext(ctx, "UPDATE model_calls SET outcome='interrupted' WHERE outcome='in-progress'")
	return err
}

func (r budgetRepo) PruneCalls(ctx context.Context, before time.Time) error {
	_, err := r.tx.ExecContext(ctx, "DELETE FROM model_calls WHERE started_at < ?", nanos(before))
	return err
}

func (r budgetRepo) Calls(ctx context.Context, from, until time.Time, filter budget.CallKey) (budget.UsageReport, error) {
	var report budget.UsageReport
	where := []string{"started_at>=?", "started_at<?"}
	args := []any{nanos(from), nanos(until)}
	for _, field := range []struct{ column, value string }{{"protocol", filter.Protocol}, {"model", filter.Model}, {"operation", filter.Operation}} {
		if field.value != "" {
			where = append(where, field.column+"=?")
			args = append(args, field.value)
		}
	}
	// Fold one indexed pass. Memory grows with the number of groups and the recent
	// limit. Domain addition saturates even if a remote service supplies huge counts.
	rows, err := r.tx.QueryContext(ctx, "SELECT "+callColumns+" FROM model_calls WHERE "+strings.Join(where, " AND ")+" ORDER BY started_at DESC,id DESC", args...)
	if err != nil {
		return report, err
	}
	defer rows.Close()
	groups := map[budget.CallKey]budget.UsageTotals{}
	for rows.Next() {
		var c budget.Call
		var stamp int64
		if err := rows.Scan(&c.ID, &stamp, &c.DurationMS, &c.DurationKnown, &c.HTTPAttempts, &c.Protocol, &c.Model, &c.Operation, &c.Outcome, &c.Input.Value, &c.Input.Source, &c.Output.Value, &c.Output.Source, &c.EstimatedCostMicros, &c.CostComplete); err != nil {
			return report, err
		}
		c.StartedAt = time.Unix(0, stamp).UTC()
		report.Observe(c, groups)
	}
	report.Summarize(groups)
	return report, rows.Err()
}
