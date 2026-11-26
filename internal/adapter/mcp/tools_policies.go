package mcp

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type validateArgs struct {
	Text *string `json:"text"`
}

func (t tools) policyTools() {
	register(t, protocol.Policies, "Read the policy catalog.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		if t.Policies == nil {
			return nil, missing()
		}
		v, err := t.Policies.View(ctx)
		return apitypes.FromPolicies(v), err
	})
	s := schema[validateArgs]()
	s.Properties["text"].MaxLength = new(256 << 10)
	register(t, protocol.Validate, "Validate policy text locally without loading it (up to 256 KiB).", s, func(_ context.Context, args validateArgs) (any, error) {
		if args.Text == nil || len(*args.Text) > 256<<10 {
			return nil, errs.Invalid("Invalid request", "text is required and must be at most 256 KiB.")
		}
		if t.Policies == nil {
			return nil, missing()
		}
		name, p := t.Policies.Validate(*args.Text)
		v := apitypes.FromPolicyValidation(name, p, "")
		return struct {
			Name     string                   `json:"name"`
			Problems []apitypes.PolicyProblem `json:"problems"`
		}{v.Name, v.Problems}, nil
	})
}
