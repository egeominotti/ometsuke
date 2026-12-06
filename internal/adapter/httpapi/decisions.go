package httpapi

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"strconv"
	"strings"
)

func decisionID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 || raw[0] < '0' || raw[0] > '9' {
		return 0, errs.Invalid("Invalid case ID", "Use a positive decimal case number.")
	}
	return id, nil
}
func (s *server) ListDecisions(ctx context.Context, _ apitypes.ListDecisionsRequestObject) (apitypes.ListDecisionsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global decision cases"); err != nil {
		return nil, err
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	v, err := s.desk.List(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.ListDecisions200JSONResponse(apitypes.FromDecisions(v)), nil
}
func (s *server) GetDeskOverview(ctx context.Context, _ apitypes.GetDeskOverviewRequestObject) (apitypes.GetDeskOverviewResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global decision overview"); err != nil {
		return nil, err
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	v, err := s.desk.Overview(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetDeskOverview200JSONResponse(apitypes.FromDeskOverview(v)), nil
}
func (s *server) GetCase(ctx context.Context, q apitypes.GetCaseRequestObject) (apitypes.GetCaseResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global decision cases"); err != nil {
		return nil, err
	}
	id, err := decisionID(q.ID)
	if err != nil {
		return nil, err
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	v, err := s.desk.Case(ctx, id)
	if err != nil {
		return nil, err
	}
	return apitypes.GetCase200JSONResponse(apitypes.FromCase(v)), nil
}
func (s *server) SealCase(ctx context.Context, q apitypes.SealCaseRequestObject) (apitypes.SealCaseResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids sealing global decision cases"); err != nil {
		return nil, err
	}
	id, err := decisionID(q.ID)
	if err != nil {
		return nil, err
	}
	if q.Body == nil || (q.Body.Verdict != apitypes.HumanVerdictApproved && q.Body.Verdict != apitypes.HumanVerdictRejected) {
		return nil, errs.Invalid("Invalid verdict", "Choose approved or rejected.")
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	if err = s.desk.Seal(ctx, id, audit.Verdict(q.Body.Verdict), q.Body.Reason); err != nil {
		return nil, err
	}
	return apitypes.SealCase204Response{}, nil
}
func (s *server) AskCase(ctx context.Context, q apitypes.AskCaseRequestObject) (apitypes.AskCaseResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids querying global decision cases"); err != nil {
		return nil, err
	}
	id, err := decisionID(q.ID)
	if err != nil {
		return nil, err
	}
	if q.Body == nil {
		return nil, errs.Invalid("Invalid question", "Provide a question.")
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	v, err := s.desk.Ask(ctx, id, q.Body.Question)
	if err != nil {
		return nil, err
	}
	return apitypes.AskCase200JSONResponse(apitypes.FromCaseAnswer(v)), nil
}
func (s *server) GetEntryInsight(ctx context.Context, q apitypes.GetEntryInsightRequestObject) (apitypes.GetEntryInsightResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global entry insights"); err != nil {
		return nil, err
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	v, err := s.desk.EntryInsight(ctx, ledger.EntryID(q.ID))
	if err != nil {
		return nil, err
	}
	return apitypes.GetEntryInsight200JSONResponse(apitypes.FromEntryInsight(v)), nil
}
func (s *server) GetProcessInsight(ctx context.Context, q apitypes.GetProcessInsightRequestObject) (apitypes.GetProcessInsightResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global process insights"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(q.Params.ExecID) == "" {
		return nil, errs.Invalid("Invalid process", "Provide its exec_id.")
	}
	if s.desk == nil {
		return nil, notBuilt()
	}
	v, err := s.desk.ProcessInsight(ctx, ledger.ExecID(q.Params.ExecID))
	if err != nil {
		return nil, err
	}
	return apitypes.GetProcessInsight200JSONResponse(apitypes.FromProcessInsight(v)), nil
}
func (s *server) GetGraphs(ctx context.Context, q apitypes.GetGraphsRequestObject) (apitypes.GetGraphsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids inspecting global decision graphs"); err != nil {
		return nil, err
	}
	if s.graphs == nil {
		return nil, notBuilt()
	}
	var name string
	if q.Params.Graph != nil {
		name = *q.Params.Graph
	}
	v, err := s.graphs.View(ctx, name)
	if err != nil {
		return nil, err
	}
	return apitypes.GetGraphs200JSONResponse(apitypes.FromGraphs(v)), nil
}

func (s *server) ReplayGraph(ctx context.Context, q apitypes.ReplayGraphRequestObject) (apitypes.ReplayGraphResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids replaying global decision graphs"); err != nil {
		return nil, err
	}
	if s.graphs == nil {
		return nil, notBuilt()
	}
	v, err := s.graphs.Replay(ctx, q.Name)
	if err != nil {
		return nil, err
	}
	return apitypes.ReplayGraph200JSONResponse(apitypes.FromGraphReplay(v)), nil
}
