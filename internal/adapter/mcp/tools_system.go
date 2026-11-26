package mcp

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type auditArgs struct {
	Limit *int `json:"limit,omitempty"`
}

func (t tools) systemTools() {
	register(t, protocol.Health, "Read current agent health.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		if t.Health == nil {
			return nil, missing()
		}
		v, err := t.Health.Report(ctx)
		return apitypes.FromReport(v), err
	})
	s := schema[auditArgs]()
	bounded(s.Properties["limit"], 1, audits.MaxRows, 50)
	register(t, protocol.Audit, "Read the newest audit rows.", s, func(ctx context.Context, args auditArgs) (any, error) {
		limit := 50
		if args.Limit != nil {
			limit = *args.Limit
		}
		if limit < 1 || limit > audits.MaxRows {
			return nil, errs.Invalid("Invalid request", "limit must be between 1 and 500.")
		}
		if t.Audit == nil {
			return nil, missing()
		}
		v, err := t.Audit.Rows(ctx, limit)
		return apitypes.FromAuditRows(v), err
	})
}
