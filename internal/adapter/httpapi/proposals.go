package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

func (s *server) ListPolicyDrafts(ctx context.Context, _ apitypes.ListPolicyDraftsRequestObject) (apitypes.ListPolicyDraftsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global policy drafts"); err != nil {
		return nil, err
	}
	if s.proposals == nil {
		return apitypes.ListPolicyDrafts200JSONResponse{Drafts: []apitypes.PolicyDraft{}}, nil
	}
	drafts, err := s.proposals.ListPolicyDrafts(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.ListPolicyDrafts200JSONResponse(apitypes.FromPolicyDraftList(drafts)), nil
}

func (s *server) ListCaseRecommendations(ctx context.Context, q apitypes.ListCaseRecommendationsRequestObject) (apitypes.ListCaseRecommendationsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global case recommendations"); err != nil {
		return nil, err
	}
	id, err := decisionID(q.ID)
	if err != nil {
		return nil, err
	}
	if s.proposals == nil {
		return apitypes.ListCaseRecommendations200JSONResponse{Recommendations: []apitypes.CaseRecommendation{}}, nil
	}
	recs, err := s.proposals.ListCaseRecommendations(ctx, id)
	if err != nil {
		return nil, err
	}
	return apitypes.ListCaseRecommendations200JSONResponse(apitypes.FromCaseRecommendationList(recs)), nil
}

func (s *server) DraftCasePolicy(ctx context.Context, q apitypes.DraftCasePolicyRequestObject) (apitypes.DraftCasePolicyResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids drafting policies for global cases"); err != nil {
		return nil, err
	}
	id, err := decisionID(q.ID)
	if err != nil {
		return nil, err
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	draft, err := s.desk.DraftPolicy(ctx, id)
	if err != nil {
		return nil, err
	}
	return apitypes.DraftCasePolicy200JSONResponse(apitypes.FromCasePolicyDraft(draft)), nil
}
