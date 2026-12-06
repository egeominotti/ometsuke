package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) Assist(ctx context.Context, q apitypes.AssistRequestObject) (apitypes.AssistResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids querying the global hub assistant"); err != nil {
		return nil, err
	}
	if q.Body == nil {
		return nil, errs.Invalid("Invalid question", "Provide a section and question.")
	}
	if s.assistant == nil {
		return nil, notBuilt()
	}
	b := q.Body
	req := assist.Request{Section: string(b.Section), Question: b.Question, DraftPolicy: b.DraftPolicy != nil && *b.DraftPolicy}
	if b.Topic != nil {
		req.Topic = string(*b.Topic)
	}
	if b.CaseID != nil {
		req.CaseID = *b.CaseID
	}
	if b.PolicyName != nil {
		req.PolicyName = *b.PolicyName
	}
	if b.GraphName != nil {
		req.GraphName = *b.GraphName
	}
	if b.GraphStep != nil {
		req.GraphStep = *b.GraphStep
	}
	if b.UsageFrom != nil {
		req.UsageFrom = *b.UsageFrom
	}
	if b.UsageTo != nil {
		req.UsageTo = *b.UsageTo
	}
	if b.AlertID != nil {
		req.AlertID = *b.AlertID
	}
	if b.SignalID != nil {
		req.SignalID = *b.SignalID
	}
	if b.EntryID != nil {
		req.Entry = ledger.EntryID(*b.EntryID)
	}
	a, err := s.assistant.Ask(ctx, req)
	if err != nil {
		return nil, err
	}
	out := apitypes.Assist200JSONResponse{Model: a.Model}
	for _, c := range a.Claims {
		out.Claims = append(out.Claims, apitypes.AssistClaim{Text: c.Text, Refs: c.Refs})
	}
	for _, src := range a.Sources {
		out.Sources = append(out.Sources, apitypes.AssistSource{N: src.N, Label: src.Label})
	}
	if d := a.Draft; d != nil {
		out.Draft = &apitypes.AssistDraft{Activity: apitypes.AssistDraftActivity(d.Activity), Name: d.Name, Path: d.Path, Scope: "exact"}
	}
	return out, nil
}
