package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

// ProposalRepository stores non-enforcing agent policy drafts and case
// recommendations separately from kept policies and operator seals.
type ProposalRepository interface {
	SavePolicyDraft(ctx context.Context, d proposal.PolicyDraft) error
	GetPolicyDraft(ctx context.Context, name string) (proposal.PolicyDraft, error)
	ListPolicyDrafts(ctx context.Context) ([]proposal.PolicyDraft, error)
	DeletePolicyDraft(ctx context.Context, name string) error
	AddCaseRecommendation(ctx context.Context, r proposal.CaseRecommendation) (proposal.CaseRecommendation, error)
	ListCaseRecommendations(ctx context.Context, caseID int) ([]proposal.CaseRecommendation, error)
}
