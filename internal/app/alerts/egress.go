package alerts

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

// RecordEgress shares the alert transaction and opt-in destination settings with ledger signals.
func RecordEgress(ctx context.Context, r port.Repos, target egress.Target, attempts []egress.Attempt, now time.Time) error {
	var enabled *bool
	buffer := map[string]alert.Record{}
	for _, a := range attempts {
		if a.Verdict != "outside" && a.Verdict != "denied" {
			continue
		}
		if enabled == nil {
			v, err := setting(ctx, r, enabledKey)
			if err != nil {
				return err
			}
			enabled = new(v == "true")
		}
		record, ok := alert.FromEgress(target, a, *enabled, now)
		if !ok {
			continue
		}
		if old, ok := buffer[record.ID]; ok {
			record = old.MergeEgress(record)
		}
		buffer[record.ID] = record
	}
	for _, record := range buffer {
		if err := r.Alerts().Add(ctx, record); err != nil {
			return err
		}
	}
	return nil
}
