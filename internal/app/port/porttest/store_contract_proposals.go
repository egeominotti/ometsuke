package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

func proposalsRoundTrip(t *testing.T, u port.UnitOfWork) {
	t1 := epoch
	t2 := epoch.Add(time.Minute)
	d1 := proposal.PolicyDraft{Name: "watch-alpha", AgentName: "agent-a", YAML: "apiVersion: cilium.io/v1alpha1\n", Reason: "observe alpha", CreatedAt: t1}
	d2 := proposal.PolicyDraft{Name: "watch-beta", AgentName: "agent-b", YAML: "apiVersion: cilium.io/v1alpha1\n", Reason: "observe beta", CreatedAt: t2}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if err := r.Proposals().SavePolicyDraft(ctx, d1); err != nil {
			return err
		}
		return r.Proposals().SavePolicyDraft(ctx, d2)
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		got, err := r.Proposals().GetPolicyDraft(ctx, "watch-alpha")
		if err != nil {
			return err
		}
		if got.Name != d1.Name || got.AgentName != d1.AgentName || got.Reason != d1.Reason {
			t.Fatalf("GetPolicyDraft = %+v, want %+v", got, d1)
		}
		list, err := r.Proposals().ListPolicyDrafts(ctx)
		if err != nil {
			return err
		}
		if len(list) != 2 || list[0].Name != "watch-beta" || list[1].Name != "watch-alpha" {
			t.Fatalf("ListPolicyDrafts = %+v", list)
		}
		if err := r.Proposals().DeletePolicyDraft(ctx, "watch-alpha"); err != nil {
			return err
		}
		if _, err := r.Proposals().GetPolicyDraft(ctx, "watch-alpha"); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("after delete: %v, want ErrNotFound", err)
		}
		return nil
	})
	var r1, r2 proposal.CaseRecommendation
	do(t, u, func(ctx context.Context, r port.Repos) (err error) {
		r1, err = r.Proposals().AddCaseRecommendation(ctx, proposal.CaseRecommendation{
			CaseID: 4, AgentName: "agent-a", Verdict: proposal.VerdictReview, Summary: "check lineage", CreatedAt: t1,
		})
		if err != nil {
			return err
		}
		r2, err = r.Proposals().AddCaseRecommendation(ctx, proposal.CaseRecommendation{
			CaseID: 4, AgentName: "agent-b", Verdict: proposal.VerdictRejected, Summary: "expected cron", CreatedAt: t2,
		})
		return err
	})
	if r1.ID < 1 || r2.ID <= r1.ID {
		t.Fatalf("recommendation IDs did not rise: %d, %d", r1.ID, r2.ID)
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		recs, err := r.Proposals().ListCaseRecommendations(ctx, 4)
		if err != nil {
			return err
		}
		if len(recs) != 2 || recs[0].ID != r2.ID || recs[1].ID != r1.ID {
			t.Fatalf("ListCaseRecommendations = %+v", recs)
		}
		return nil
	})
}
