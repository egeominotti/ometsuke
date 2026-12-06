package httpapi

import (
	"context"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// ListContainers answers listContainers.
func (s *server) ListContainers(ctx context.Context, _ apitypes.ListContainersRequestObject) (apitypes.ListContainersResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids listing global hub containers"); err != nil {
		return nil, err
	}
	cs, err := s.viewer.Containers(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.ListContainers200JSONResponse(apitypes.FromContainers(cs)), nil
}

// GetDensity answers getDensity. The generated server does not check the
// parameters' bounds; the domain does and answers errs.ErrInvalid. The
// domain reads a zero window or bucket count as its default, which the
// contract gives only an absent parameter, so a zero one is refused here.
func (s *server) GetDensity(ctx context.Context, req apitypes.GetDensityRequestObject) (apitypes.GetDensityResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global ledger density"); err != nil {
		return nil, err
	}
	for _, param := range []struct {
		name  string
		value *int
	}{{"window_seconds", req.Params.WindowSeconds}, {"buckets", req.Params.Buckets}} {
		if param.value != nil && *param.value == 0 {
			return nil, fmt.Errorf("%s is 0; leave it out for the default: %w", param.name, errs.ErrInvalid)
		}
	}
	var window time.Duration
	var buckets int
	if p := req.Params.WindowSeconds; p != nil {
		// Clamp first, so a huge number cannot wrap into a valid window; the
		// domain refuses what is left out of range.
		secs := min(max(*p, -1), int(ledger.MaxDensityWindow/time.Second)+1)
		window = time.Duration(secs) * time.Second
	}
	if p := req.Params.Buckets; p != nil {
		buckets = *p
	}
	read := s.viewer.Density
	if req.Params.Realtime != nil && *req.Params.Realtime {
		read = s.viewer.DensityNow
	}
	d, err := read(ctx, window, buckets)
	if err != nil {
		return nil, err
	}
	return apitypes.GetDensity200JSONResponse(apitypes.FromDensity(d)), nil
}
