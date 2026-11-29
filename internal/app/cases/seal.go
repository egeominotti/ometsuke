package cases

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

func (s *Service) Seal(ctx context.Context, id int, v audit.Verdict, reason string) error {
	return s.uow.Do(ctx, func(r port.Repos) error {
		c, err := r.Cases().Get(ctx, id)
		if err != nil {
			return err
		}
		seal, err := audit.NewSeal(audit.Operator(domainauth.OperatorName(ctx, s.operator)), s.clock(), v, reason, c.ReasonDraft)
		if err != nil {
			return err
		}
		rec, err := c.SealWith(seal)
		if err != nil {
			return err
		}
		if err := r.Cases().Put(ctx, c); err != nil {
			return err
		}
		_, err = r.Audit().Append(ctx, rec)
		return err
	})
}
