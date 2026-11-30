package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// notBuilt answers an operation whose area a later task of the plan builds.
func notBuilt() error {
	return errs.NotConfigured("Not built yet", "This section arrives with a later task of the plan.")
}

// GetAgent answers getAgent.
func (s *server) GetAgent(context.Context, apitypes.GetAgentRequestObject) (apitypes.GetAgentResponseObject, error) {
	if s.agent == nil {
		return nil, notBuilt()
	}
	return apitypes.GetAgent200JSONResponse(apitypes.FromConnection(s.agent.State())), nil
}

// ConnectAgent answers connectAgent; the errors of Connect go to
// writeError: 400, 409, or 502 with what is wrong.
func (s *server) ConnectAgent(ctx context.Context, req apitypes.ConnectAgentRequestObject) (apitypes.ConnectAgentResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids changing the local hub Tetragon socket"); err != nil {
		return nil, err
	}
	if s.agent == nil {
		return nil, notBuilt()
	}
	if err := s.agent.Connect(ctx, req.Body.Socket); err != nil {
		return nil, err
	}
	return apitypes.ConnectAgent204Response{}, nil
}

// CheckSession answers checkSession: past the guard, the token is this
// run's. It changes nothing.
func (s *server) CheckSession(_ context.Context, req apitypes.CheckSessionRequestObject) (apitypes.CheckSessionResponseObject, error) {
	if req.Body != nil && len(*req.Body) != 0 {
		return nil, errs.Invalid(invalidTitle, "The body must be an empty object, {}.")
	}
	return apitypes.CheckSession204Response{}, nil
}
