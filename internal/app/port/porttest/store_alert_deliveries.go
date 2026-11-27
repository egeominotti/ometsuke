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

func (r alertRepo) SettleChannel(_ context.Context, d alert.Delivery) error {
	if r.readOnly {
		return errReadOnly
	}
	record := r.d.alerts[d.ID]
	for i, old := range record.Deliveries {
		if old.Channel == d.Channel && old.State == alert.Pending && old.Attempts+1 == d.Attempts {
			record.Deliveries = slices.Clone(record.Deliveries)
			record.Deliveries[i] = d.Receipt
			r.d.alerts[d.ID] = record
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
