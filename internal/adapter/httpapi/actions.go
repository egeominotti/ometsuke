package httpapi

import (
	"context"
	"math"
	"strconv"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/actions"
	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) ExecuteAction(ctx context.Context, req apitypes.ExecuteActionRequestObject) (apitypes.ExecuteActionResponseObject, error) {
	if s.actions == nil {
		return nil, notBuilt()
	}
	b := req.Body
	if b == nil {
		return nil, errs.Invalid(invalidTitle, "Provide the response action and reason.")
	}
	in := actions.Input{
		Kind:   action.Kind(b.Kind),
		Reason: b.Reason,
	}
	if b.CaseID != nil {
		in.CaseID = *b.CaseID
	}
	if b.PID != nil {
		if *b.PID < 0 || *b.PID > math.MaxUint32 {
			return nil, errs.Invalid(invalidTitle, "PID must be between 0 and 4294967295.")
		}
		in.PID = uint32(*b.PID)
	}
	if b.ContainerID != nil {
		in.ContainerID = ledger.ContainerID(*b.ContainerID)
	}
	target := string(in.ContainerID)
	if in.PID > 0 {
		target = strconv.FormatUint(uint64(in.PID), 10)
	}
	subjects := []string{string(in.Kind) + ":" + target, target}
	if err := s.enforceFourEyesGate(ctx, "action-execute", subjects, b.FourEyesApprovalID); err != nil {
		return nil, err
	}
	outcome, err := s.actions.Execute(ctx, in)
	if err != nil {
		return nil, err
	}
	return apitypes.ExecuteAction200JSONResponse{
		ExecutedAt: outcome.ExecutedAt,
		Kind:       apitypes.ActionKind(outcome.Kind),
		Target:     outcome.Target,
		Success:    outcome.Success,
		Detail:     outcome.Detail,
	}, nil
}
