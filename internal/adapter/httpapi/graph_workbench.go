package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func (s *server) CompareGraphs(ctx context.Context, q apitypes.CompareGraphsRequestObject) (apitypes.CompareGraphsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids comparing global decision graphs"); err != nil {
		return nil, err
	}
	if s.graphs == nil {
		return nil, notBuilt()
	}
	if q.Body == nil {
		return nil, errs.Invalid("Invalid comparison request", "Provide two graph candidates to compare.")
	}
	b := q.Body
	req := decide.CompareRequest{
		LeftNoAt:   b.LeftNoAt,
		LeftYesAt:  b.LeftYesAt,
		RightNoAt:  b.RightNoAt,
		RightYesAt: b.RightYesAt,
	}
	if b.LeftGraph != nil {
		req.LeftGraph = *b.LeftGraph
	}
	if b.LeftYaml != nil {
		req.LeftYAML = *b.LeftYaml
	}
	if b.RightGraph != nil {
		req.RightGraph = *b.RightGraph
	}
	if b.RightYaml != nil {
		req.RightYAML = *b.RightYaml
	}
	if b.Limit != nil {
		req.Limit = *b.Limit
	}
	if b.LiveJudge != nil {
		req.LiveJudge = *b.LiveJudge
	}
	res, err := s.graphs.Compare(ctx, req)
	if err != nil {
		return nil, err
	}
	return apitypes.CompareGraphs200JSONResponse(apitypes.FromGraphCompare(res)), nil
}

func (s *server) GetGraphSource(ctx context.Context, q apitypes.GetGraphSourceRequestObject) (apitypes.GetGraphSourceResponseObject, error) {
	if s.graphs == nil {
		return nil, notBuilt()
	}
	src, err := s.graphs.Source(ctx, q.Name)
	if err != nil {
		return nil, err
	}
	return apitypes.GetGraphSource200JSONResponse(apitypes.FromGraphSource(src)), nil
}

func (s *server) ValidateGraph(ctx context.Context, q apitypes.ValidateGraphRequestObject) (apitypes.ValidateGraphResponseObject, error) {
	if s.graphs == nil {
		return nil, notBuilt()
	}
	if q.Body == nil {
		return nil, errs.Invalid("Invalid graph YAML", "Provide yaml to validate.")
	}
	v := s.graphs.ValidateYAML(ctx, q.Body.Yaml)
	return apitypes.ValidateGraph200JSONResponse(apitypes.FromGraphValidation(v)), nil
}

func (s *server) SaveGraph(ctx context.Context, q apitypes.SaveGraphRequestObject) (apitypes.SaveGraphResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids saving global decision graphs"); err != nil {
		return nil, err
	}
	if s.graphs == nil {
		return nil, notBuilt()
	}
	if q.Body == nil {
		return nil, errs.Invalid("Invalid graph save request", "Provide yaml and a seal reason.")
	}
	res, err := s.graphs.SaveGraph(ctx, q.Name, q.Body.Yaml, q.Body.Reason)
	if err != nil {
		return nil, err
	}
	return apitypes.SaveGraph200JSONResponse(apitypes.FromGraphSave(res)), nil
}
