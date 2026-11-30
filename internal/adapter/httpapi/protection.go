package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func protectionWire(v policies.ProtectionView) apitypes.ProtectionStateJSONResponse {
	out := apitypes.ProtectionStateJSONResponse{Revision: v.Revision, State: apitypes.ProtectionViewState(v.State), PolicyName: v.PolicyName, Operator: v.Operator, Reason: v.Reason, Detail: v.Detail, Trigger: v.Trigger, Candidates: []apitypes.ProtectionCandidate{}}
	for _, c := range v.Candidates {
		out.Candidates = append(out.Candidates, apitypes.ProtectionCandidate{Name: c.Name, Scope: c.Scope, Effect: c.Effect, Binding: c.Binding})
	}
	return out
}
func (s *server) GetProtection(ctx context.Context, _ apitypes.GetProtectionRequestObject) (apitypes.GetProtectionResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub protection inspection"); err != nil {
		return nil, err
	}
	if s.protection == nil {
		return nil, notBuilt()
	}
	v, err := s.protection.Protection(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetProtection200JSONResponse{ProtectionStateJSONResponse: protectionWire(v)}, nil
}
func (s *server) ChangeProtection(ctx context.Context, q apitypes.ChangeProtectionRequestObject) (apitypes.ChangeProtectionResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub protection changes"); err != nil {
		return nil, err
	}
	if s.protection == nil {
		return nil, notBuilt()
	}
	if q.Body == nil {
		return nil, errs.Invalid("Missing response profile", "Choose a policy and confirm the requested mode.")
	}
	b := q.Body
	edit := policies.ProtectionChange{Revision: b.Revision, Mode: string(b.Mode), PolicyName: b.PolicyName, ConfirmName: b.ConfirmName, Reason: b.Reason}
	if b.Binding != nil {
		edit.Binding = *b.Binding
	}
	v, err := s.protection.ChangeProtection(ctx, edit)
	if err != nil {
		return nil, err
	}
	return apitypes.ChangeProtection200JSONResponse{ProtectionStateJSONResponse: protectionWire(v)}, nil
}
