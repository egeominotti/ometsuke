package porttest

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func (r alertRepo) DueChannel(_ context.Context, c alert.Channel, at time.Time) (alert.Delivery, error) {
	var first alert.Delivery
	for _, a := range r.d.alerts {
		for _, d := range a.Deliveries {
			if d.Channel != c || d.State != alert.Pending || d.NextAttempt.After(at) {
				continue
			}
			if first.ID == "" || cmp.Or(d.NextAttempt.Compare(first.NextAttempt), cmp.Compare(a.ID, first.ID)) < 0 {
				first = alert.Delivery{Notification: a.Notification, Receipt: d}
			}
		}
	}
	if first.ID == "" {
		return first, errs.ErrNotFound
	}
	return first, nil
}

func (r alertRepo) EmailReceipt(_ context.Context, id string) (alert.Receipt, error) {
	for _, receipt := range r.d.alerts[id].Deliveries {
		if receipt.Channel == alert.Email {
			return receipt, nil
		}
	}
	return alert.Receipt{}, errs.ErrNotFound
}

func (r alertRepo) HasUncertainEmail(ctx context.Context) (bool, error) {
	for id := range r.d.alerts {
		if receipt, _ := r.EmailReceipt(ctx, id); receipt.State == alert.Uncertain {
			return true, nil
		}
	}
	return false, nil
}

func (r alertRepo) UncertainEmails(ctx context.Context, after string, limit int) ([]alert.Record, error) {
	if limit < 1 {
		return nil, errs.ErrInvalid
	}
	var records []alert.Record
	for id, a := range r.d.alerts {
		if id > after {
			if receipt, _ := r.EmailReceipt(ctx, id); receipt.State == alert.Uncertain {
				records = append(records, alert.Record{Notification: a.Notification, Deliveries: []alert.Receipt{receipt}})
			}
		}
	}
	slices.SortFunc(records, func(a, b alert.Record) int { return cmp.Compare(a.ID, b.ID) })
	return records[:min(len(records), limit)], nil
}

func (r alertRepo) UpdateReceipt(_ context.Context, id string, before, after alert.Receipt) error {
	if r.readOnly {
		return errReadOnly
	}
	if before.Channel != after.Channel {
		return errs.ErrInvalid
	}
	record := r.d.alerts[id]
	for i, old := range record.Deliveries {
		if old.Channel == before.Channel && old.State == before.State && old.Attempts == before.Attempts && old.AttemptRevision == before.AttemptRevision {
			record.Deliveries = slices.Clone(record.Deliveries)
			record.Deliveries[i] = after
			r.d.alerts[id] = record
			return nil
		}
	}
	return errs.ErrConflict
}

func (r alertRepo) DisableChannel(_ context.Context, c alert.Channel) error {
	if r.readOnly {
		return errReadOnly
	}
	for id, a := range r.d.alerts {
		for i, d := range a.Deliveries {
			if d.Channel == c && d.State == alert.Pending {
				a.Deliveries = slices.Clone(a.Deliveries)
				a.Deliveries[i].State = alert.Disabled
				a.Deliveries[i].NextAttempt = time.Time{}
				r.d.alerts[id] = a
			}
		}
	}
	return nil
}
