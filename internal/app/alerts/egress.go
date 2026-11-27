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
	var subscribed *subscriptions
	buffer := map[string]alert.Record{}
	for _, a := range attempts {
		if a.Verdict != "outside" && a.Verdict != "denied" {
			continue
		}
		if subscribed == nil {
			var err error
			subscribed, err = loadSubscriptions(ctx, r)
			if err != nil {
				return err
			}
		}
		record, ok := alert.FromEgress(target, a, subscribed.webhook, now)
		if !ok {
			continue
		}
		if old, ok := buffer[record.ID]; ok {
			record = old.MergeEgress(record)
		}
		buffer[record.ID] = record
	}
	for _, record := range buffer {
		if err := subscribed.add(ctx, r.Alerts(), record, now); err != nil {
			return err
		}
	}
	return nil
}
