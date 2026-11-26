package mcp

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type caseArgs struct {
	ID int `json:"id"`
}

func (t tools) caseTools() {
	register(t, protocol.Cases, "List waiting and sealed cases.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		if t.Desk == nil {
			return nil, missing()
		}
		v, err := t.Desk.List(ctx)
		return apitypes.FromDecisions(v), err
	})
	s := schema[caseArgs]()
	s.Properties["id"].Minimum = new(1.0)
	register(t, protocol.Case, "Read a case and its recorded evidence.", s, func(ctx context.Context, args caseArgs) (any, error) {
		if args.ID < 1 {
			return nil, errs.Invalid("Invalid request", "id must be a positive integer.")
		}
		if t.Desk == nil {
			return nil, missing()
		}
		v, err := t.Desk.Case(ctx, args.ID)
		return apitypes.FromCase(v), err
	})
}
