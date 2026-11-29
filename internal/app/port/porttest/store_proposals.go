package porttest

import (
	"cmp"
	"context"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

type proposalRepo struct {
	d        *data
	readOnly bool
}

func (p proposalRepo) SavePolicyDraft(_ context.Context, d proposal.PolicyDraft) error {
	if p.readOnly {
		return errReadOnly
	}
	if err := d.Check(); err != nil {
		return err
	}
	d.CreatedAt = d.CreatedAt.UTC()
	p.d.policyDrafts[d.Name] = d
	return nil
}

func (p proposalRepo) GetPolicyDraft(_ context.Context, name string) (proposal.PolicyDraft, error) {
	d, ok := p.d.policyDrafts[name]
	if !ok {
		return proposal.PolicyDraft{}, errs.ErrNotFound
	}
	return d, nil
}

func (p proposalRepo) ListPolicyDrafts(_ context.Context) ([]proposal.PolicyDraft, error) {
	out := make([]proposal.PolicyDraft, 0, len(p.d.policyDrafts))
	for _, d := range p.d.policyDrafts {
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b proposal.PolicyDraft) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}

func (p proposalRepo) DeletePolicyDraft(_ context.Context, name string) error {
	if p.readOnly {
		return errReadOnly
	}
	delete(p.d.policyDrafts, name)
	return nil
}

func (p proposalRepo) AddCaseRecommendation(_ context.Context, r proposal.CaseRecommendation) (proposal.CaseRecommendation, error) {
	if p.readOnly {
		return proposal.CaseRecommendation{}, errReadOnly
	}
	if err := r.Check(); err != nil {
		return proposal.CaseRecommendation{}, err
	}
	p.d.nextRecID++
	r.ID = p.d.nextRecID
	r.CreatedAt = r.CreatedAt.UTC()
	p.d.recommendations = append(p.d.recommendations, r)
	return r, nil
}

func (p proposalRepo) ListCaseRecommendations(_ context.Context, caseID int) ([]proposal.CaseRecommendation, error) {
	if caseID < 1 {
		return nil, errs.Invalid("Invalid case ID", "Case ID must be positive.")
	}
	var out []proposal.CaseRecommendation
	for _, r := range p.d.recommendations {
		if r.CaseID == caseID {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b proposal.CaseRecommendation) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(b.ID, a.ID))
	})
	return out, nil
}
