package proposals_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/proposals"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

func TestProposePolicyStoresDraftAuditsAndNeverEnforces(t *testing.T) {
	store := porttest.NewStore()
	schema := porttest.NewPolicySchema()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	svc := proposals.New(store, schema, func() time.Time { return now })

	text, err := proposal.WatchPolicyYAML("watch-tmp-bin", "connections", "/tmp/payload")
	if err != nil {
		t.Fatal(err)
	}
	schema.Accept(policy.Spec{Name: "watch-tmp-bin", Text: text, DeclaredMode: policy.Watch}, text)
	draft, problems, err := svc.ProposePolicy(t.Context(), "triage-bot", text, "Watch suspicious /tmp binary")
	if err != nil || len(problems) != 0 {
		t.Fatalf("ProposePolicy = %+v, %+v, %v", draft, problems, err)
	}
	if draft.Name != "watch-tmp-bin" || draft.AgentName != "triage-bot" {
		t.Fatalf("unexpected draft %+v", draft)
	}
	drafts, err := svc.ListPolicyDrafts(t.Context())
	if err != nil || len(drafts) != 1 {
		t.Fatalf("ListPolicyDrafts = %+v, %v", drafts, err)
	}

	// Verify kept_policies was untouched and audit logged an agent-proposal.
	var kept []policy.Copy
	var records []audit.Record
	if err := store.Read(t.Context(), func(r port.Repos) (err error) {
		kept, err = r.Policies().List(t.Context())
		if err != nil {
			return err
		}
		records, err = r.Audit().Newest(t.Context(), 10)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 {
		t.Fatalf("kept_policies must stay empty for agent drafts, got %d", len(kept))
	}
	if len(records) != 1 || records[0].Action != audit.ActAgentProposal || records[0].Actor != audit.Agent("triage-bot") || records[0].Detail != "policy-draft" {
		t.Fatalf("unexpected audit records: %+v", records)
	}
}

func TestProposePolicyRefusesEnforceMode(t *testing.T) {
	store := porttest.NewStore()
	schema := porttest.NewPolicySchema()
	svc := proposals.New(store, schema, time.Now)
	enforceYAML := `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: bad-enforce
spec:
  options:
    - name: policy-mode
      value: enforce
`
	schema.Accept(policy.Spec{Name: "bad-enforce", Text: enforceYAML, DeclaredMode: policy.Enforce}, enforceYAML)
	if _, _, err := svc.ProposePolicy(t.Context(), "triage-bot", enforceYAML, "block it"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("expected ErrInvalid for enforce mode, got %v", err)
	}
}

func TestRecommendCaseChecksExistenceAndAudits(t *testing.T) {
	store := porttest.NewStore()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	svc := proposals.New(store, &porttest.PolicySchema{}, func() time.Time { return now })

	if _, err := svc.RecommendCase(t.Context(), "triage-bot", 99, proposal.VerdictReview, "check"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing case = %v, want ErrNotFound", err)
	}
	var caseID int
	if err := store.Do(t.Context(), func(r port.Repos) error {
		id, err := r.Cases().Add(t.Context(), casework.Case{State: casework.Waiting, Graph: "exec-in-container", Revision: 1, OpenedAt: now})
		caseID = id
		return err
	}); err != nil {
		t.Fatal(err)
	}
	rec, err := svc.RecommendCase(t.Context(), "triage-bot", caseID, proposal.VerdictApproved, "Matches unauthorized reverse shell")
	if err != nil {
		t.Fatal(err)
	}
	if rec.CaseID != caseID || rec.Verdict != proposal.VerdictApproved {
		t.Fatalf("unexpected recommendation %+v", rec)
	}
	recs, err := svc.ListCaseRecommendations(t.Context(), caseID)
	if err != nil || len(recs) != 1 {
		t.Fatalf("ListCaseRecommendations = %+v, %v", recs, err)
	}
	// Case itself must remain Waiting (never sealed by an agent).
	var c casework.Case
	if err := store.Read(t.Context(), func(r port.Repos) (err error) {
		c, err = r.Cases().Get(t.Context(), caseID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if c.State != casework.Waiting || c.Seal != nil {
		t.Fatalf("agent recommendation altered case state: %+v", c)
	}
}
