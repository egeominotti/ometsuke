package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// GetStatus answers getStatus.
func (s *server) GetStatus(ctx context.Context, _ apitypes.GetStatusRequestObject) (apitypes.GetStatusResponseObject, error) {
	if s.health == nil {
		return nil, notBuilt()
	}
	return apitypes.GetStatus200JSONResponse(apitypes.FromInstruments(s.health.Status(ctx))), nil
}

// GetHealth answers getHealth; without an agent its errs.NotConfigured goes
// to writeError as 503.
func (s *server) GetHealth(ctx context.Context, _ apitypes.GetHealthRequestObject) (apitypes.GetHealthResponseObject, error) {
	if s.health == nil {
		return nil, notBuilt()
	}
	r, err := s.health.Report(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetHealth200JSONResponse(apitypes.FromReport(r)), nil
}

// GetHealthOverview answers getHealthOverview.
func (s *server) GetHealthOverview(ctx context.Context, _ apitypes.GetHealthOverviewRequestObject) (apitypes.GetHealthOverviewResponseObject, error) {
	if s.health == nil {
		return nil, notBuilt()
	}
	return apitypes.GetHealthOverview200JSONResponse(apitypes.FromClause(s.health.Overview(ctx))), nil
}
