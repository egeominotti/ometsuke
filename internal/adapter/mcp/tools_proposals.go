package mcp

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

type proposePolicyArgs struct {
	Text   *string `json:"text"`
	Reason *string `json:"reason"`
}

type recommendCaseArgs struct {
	CaseID  int     `json:"case_id"`
	Verdict *string `json:"verdict"`
	Summary *string `json:"summary"`
}

func (t tools) proposalTools() {
	ps := schema[proposePolicyArgs]()
	ps.Properties["text"].MaxLength = new(256 << 10)
	ps.Properties["reason"].MaxLength = new(2000)
	registerProposal(t, protocol.ProposePolicy, "Submit an unproven, monitor-mode TracingPolicy draft for human review (A-4). Never loads into Tetragon.", ps, func(ctx context.Context, agent string, args proposePolicyArgs) (any, error) {
		if args.Text == nil || args.Reason == nil {
			return nil, errs.Invalid("Invalid request", "text and reason are required.")
		}
		if t.Proposals == nil {
			return nil, missing()
		}
		draft, _, err := t.Proposals.ProposePolicy(ctx, agent, *args.Text, *args.Reason)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"name":                draft.Name,
			"agent":               draft.AgentName,
			"standing":            "unproven",
			"mode":                "monitor",
			"requires_human_seal": true,
			"created_at":          draft.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		}, nil
	})

	rs := schema[recommendCaseArgs]()
	rs.Properties["case_id"].Minimum = new(1.0)
	rs.Properties["summary"].MaxLength = new(2000)
	registerProposal(t, protocol.RecommendCase, "Record a non-binding agent recommendation on an open case (A-5). Never seals the case.", rs, func(ctx context.Context, agent string, args recommendCaseArgs) (any, error) {
		if args.CaseID < 1 || args.Verdict == nil || args.Summary == nil {
			return nil, errs.Invalid("Invalid request", "case_id, verdict and summary are required.")
		}
		if t.Proposals == nil {
			return nil, missing()
		}
		rec, err := t.Proposals.RecommendCase(ctx, agent, args.CaseID, proposal.Verdict(*args.Verdict), *args.Summary)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"id":                  rec.ID,
			"case_id":             rec.CaseID,
			"agent":               rec.AgentName,
			"verdict":             string(rec.Verdict),
			"summary":             rec.Summary,
			"requires_human_seal": true,
			"created_at":          rec.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		}, nil
	})
}
