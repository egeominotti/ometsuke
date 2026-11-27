package egresscontrol

import (
	"context"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// ImportRecovery atomically appends the local CLI receipt and marks that
// event imported. The marker exceeds the HTTP operation ID limit (128 bytes).
func (s *Service) ImportRecovery(ctx context.Context, receipt egress.RecoveryReceipt) error {
	if err := receipt.Check(); err != nil {
		return err
	}
	id := "local-recovery/" + receipt.Owner + "/" + receipt.ID + "/" + receipt.Phase()
	fingerprint := "local-recovery/" + digest(receipt)
	return s.store.Do(ctx, func(repos port.Repos) error {
		repo := repos.Egress()
		marker, err := repo.Operation(ctx, id)
		if err == nil {
			if marker.Fingerprint != fingerprint {
				return errors.New("conflicting local recovery receipt")
			}
			return nil
		}
		if !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		detail := fmt.Sprintf("local restore %s generation=%s receipt=%s", receipt.Mode, receipt.Generation, receipt.ID)
		reason := "Recorded the host root operator’s local egress recovery command."
		rec := audit.ByOmetsuke(receipt.At, audit.ActEgressResult, receipt.Key, detail, reason)
		if _, err := repos.Audit().Append(ctx, rec); err != nil {
			return err
		}
		return repo.SaveOperation(ctx, egress.Operation{ID: id, Fingerprint: fingerprint, Outcome: receipt.Mode})
	})
}
