package alerts

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// UncertainEmails returns up to 50 unresolved receipts and the exclusive
// cursor for the next page, including alerts older than the overview window.
func (s *Service) UncertainEmails(ctx context.Context, after string) ([]alert.Record, string, error) {
	const pageSize = 50
	if after != "" && !alert.ValidID(after) {
		return nil, "", errs.Invalid("Invalid email queue cursor", "Use the alert ID returned with the previous page.")
	}
	var records []alert.Record
	err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		records, err = r.Alerts().UncertainEmails(ctx, after, pageSize+1)
		return err
	})
	if err != nil {
		return nil, "", err
	}
	if len(records) > pageSize {
		return records[:pageSize], records[pageSize-1].ID, nil
	}
	return records, "", nil
}

// ResolveEmail records the relay's confirmed outcome or queues an authorized
// retry in the same transaction as the operator's audit record.
func (s *Service) ResolveEmail(ctx context.Context, id string, attempts int, revision string, resolution string) error {
	if !alert.ValidID(id) || attempts < 1 || revision == "" {
		return errs.Invalid("Invalid email receipt", "Supply the alert ID, attempt count and current email settings revision.")
	}
	lock := s.locks[alert.Email]
	if err := lock.Acquire(ctx); err != nil {
		return err
	}
	defer lock.Release()
	return s.store.Do(ctx, func(r port.Repos) error {
		cfg, err := readChannel(ctx, r, alert.Email)
		if err != nil {
			return err
		}
		if cfg.revision != revision {
			return errs.Conflict("Email settings have changed", "Refresh Alert and review the current destination before resolving the receipt.")
		}
		before, err := r.Alerts().EmailReceipt(ctx, id)
		if err != nil {
			return err
		}
		if before.Attempts != attempts {
			return errs.Conflict("Email receipt has changed", "Refresh Alert and review the current attempt.")
		}
		now := s.now().UTC()
		after, err := before.ResolveEmail(resolution, cfg.enabled, cfg.revision, now)
		if err != nil {
			return err
		}
		if err := r.Alerts().UpdateReceipt(ctx, id, before, after); err != nil {
			return err
		}
		_, err = r.Audit().Append(ctx, audit.AlertEmailResolution(now, domainauth.OperatorName(ctx, s.operator), id, resolution, attempts))
		return err
	})
}
