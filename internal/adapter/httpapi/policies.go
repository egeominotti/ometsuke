package httpapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func (s *server) policyArea(name string) error {
	if !policy.LookupName(name) {
		return errs.Invalid("Invalid policy name", "Use a DNS-subdomain name.")
	}
	if s.policies == nil {
		return notBuilt()
	}
	return nil
}
func (s *server) ListPolicies(ctx context.Context, _ apitypes.ListPoliciesRequestObject) (apitypes.ListPoliciesResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope requires specifying an allowed ?node=<id> for policy listing"); err != nil {
		return nil, err
	}
	if s.policies == nil {
		return nil, notBuilt()
	}
	v, err := s.policies.View(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.ListPolicies200JSONResponse(apitypes.FromPolicies(v)), nil
}
func (s *server) GetPoliciesOverview(ctx context.Context, _ apitypes.GetPoliciesOverviewRequestObject) (apitypes.GetPoliciesOverviewResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub policy overview"); err != nil {
		return nil, err
	}
	if s.policies == nil {
		return nil, notBuilt()
	}
	v, err := s.policies.Overview(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetPoliciesOverview200JSONResponse(apitypes.FromPoliciesOverview(v)), nil
}
func (s *server) GetPolicy(ctx context.Context, r apitypes.GetPolicyRequestObject) (apitypes.GetPolicyResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub policy inspection"); err != nil {
		return nil, err
	}
	if err := s.policyArea(r.Name); err != nil {
		return nil, err
	}
	v, err := s.policies.Policy(ctx, r.Name)
	if err != nil {
		return nil, err
	}
	return apitypes.GetPolicy200JSONResponse(apitypes.FromPolicy(v)), nil
}
func (s *server) GetEnforcePreview(ctx context.Context, r apitypes.GetEnforcePreviewRequestObject) (apitypes.GetEnforcePreviewResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub policy preview"); err != nil {
		return nil, err
	}
	if err := s.policyArea(r.Name); err != nil {
		return nil, err
	}
	if revision := r.Params.ProtectionRevision; revision != nil {
		if s.protection == nil {
			return nil, notBuilt()
		}
		v, err := s.protection.ReviewPreview(ctx, r.Name, *revision)
		if err != nil {
			return nil, err
		}
		out := apitypes.FromPreview(v)
		if s.requireFourEyes {
			reqFE := true
			out.RequireFourEyes = &reqFE
		}
		return apitypes.GetEnforcePreview200JSONResponse(out), nil
	}
	v, err := s.policies.EnforcePreview(ctx, r.Name)
	if err != nil {
		return nil, err
	}
	out := apitypes.FromPreview(v)
	if s.requireFourEyes {
		reqFE := true
		out.RequireFourEyes = &reqFE
	}
	return apitypes.GetEnforcePreview200JSONResponse(out), nil
}
func (s *server) ValidatePolicy(ctx context.Context, r apitypes.ValidatePolicyRequestObject) (apitypes.ValidatePolicyResponseObject, error) {
	if s.policies == nil {
		return nil, notBuilt()
	}
	name, ps := s.policies.Validate(r.Body.Text)
	return apitypes.ValidatePolicy200JSONResponse(apitypes.FromPolicyValidation(name, ps, domainauth.OperatorName(ctx, s.policies.Operator()))), nil
}
func (s *server) LoadPolicy(ctx context.Context, r apitypes.LoadPolicyRequestObject) (apitypes.LoadPolicyResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids loading policies on the local hub"); err != nil {
		return nil, err
	}
	if s.policies == nil {
		return nil, notBuilt()
	}
	name, err := s.policies.Load(ctx, r.Body.Text, r.Body.Reason)
	if err != nil {
		return nil, err
	}
	return apitypes.LoadPolicy200JSONResponse{Name: name}, nil
}
func (s *server) EnforcePolicy(ctx context.Context, r apitypes.EnforcePolicyRequestObject) (apitypes.EnforcePolicyResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids enforcing policies on the local hub"); err != nil {
		return nil, err
	}
	if err := s.policyArea(r.Name); err != nil {
		return nil, err
	}
	if r.Body == nil {
		return nil, errs.Invalid(invalidTitle, "Provide confirmation and a written reason.")
	}
	if r.Body.Confirm != r.Name {
		return nil, errs.Invalid("Confirmation mismatch", "Type the exact policy name to confirm enforcement.")
	}
	if strings.TrimSpace(r.Body.Reason) == "" {
		return nil, fmt.Errorf("%w: enforcing a policy requires a written reason", errs.ErrSealRequired)
	}
	if r.Body.ProtectionRevision != nil && s.protection == nil {
		return nil, notBuilt()
	}
	var policyYAML string
	if r.Body.FourEyesApprovalID != nil && strings.TrimSpace(*r.Body.FourEyesApprovalID) != "" {
		if st, ok := s.fourEyesStore(); ok {
			if existing, gerr := st.GetFourEyesApproval(ctx, strings.TrimSpace(*r.Body.FourEyesApprovalID)); gerr == nil && !existing.MatchesPayload("") {
				if pv, perr := s.policies.Policy(ctx, r.Name); perr == nil {
					policyYAML = pv.Text
				}
			}
		}
	}
	if err := s.enforceFourEyesGateWithPayload(ctx, "policy-enforce", "", []string{r.Name}, r.Body.FourEyesApprovalID, policyYAML); err != nil {
		return nil, err
	}
	var err error
	if revision := r.Body.ProtectionRevision; revision != nil {
		err = s.protection.EnforceReview(ctx, r.Name, r.Body.Reason, r.Body.Confirm, *revision)
	} else {
		err = s.policies.Enforce(ctx, r.Name, r.Body.Reason, r.Body.Confirm)
	}
	if err != nil {
		return nil, err
	}
	return apitypes.EnforcePolicy204Response{}, nil
}
func (s *server) WatchPolicy(ctx context.Context, r apitypes.WatchPolicyRequestObject) (apitypes.WatchPolicyResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids changing policies on the local hub"); err != nil {
		return nil, err
	}
	if err := s.policyArea(r.Name); err != nil {
		return nil, err
	}
	if err := s.policies.Watch(ctx, r.Name, r.Body.Reason, r.Body.Confirm); err != nil {
		return nil, err
	}
	return apitypes.WatchPolicy204Response{}, nil
}
