package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/settings"
)

func (s *server) GetSettings(ctx context.Context, _ apitypes.GetSettingsRequestObject) (apitypes.GetSettingsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global hub settings"); err != nil {
		return nil, err
	}
	var v settings.View
	if s.settings != nil {
		v = s.settings.View(ctx)
	}
	return apitypes.GetSettings200JSONResponse(apitypes.FromSettings(v)), nil
}
