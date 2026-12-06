package httpapi

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/actions"
	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) ExecuteAction(ctx context.Context, req apitypes.ExecuteActionRequestObject) (apitypes.ExecuteActionResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub actions; use /api/v1/nodes/{id}/actions"); err != nil {
		return nil, err
	}
	if s.actions == nil {
		return nil, notBuilt()
	}
	b := req.Body
	if b == nil {
		return nil, errs.Invalid(invalidTitle, "Provide the response action and reason.")
	}
	hasPID := b.PID != nil && *b.PID > 0
	hasContainer := b.ContainerID != nil && strings.TrimSpace(*b.ContainerID) != ""
	if hasPID && hasContainer {
		return nil, errs.Invalid(invalidTitle, "Specify either pid or container_id, not both.")
	}
	in := actions.Input{
		Kind:   action.Kind(b.Kind),
		Reason: b.Reason,
	}
	if b.CaseID != nil {
		in.CaseID = *b.CaseID
	}
	if b.PID != nil {
		if *b.PID < 0 || *b.PID > math.MaxInt32 {
			return nil, errs.Invalid(invalidTitle, "PID must be between 0 and 2147483647.")
		}
		in.PID = uint32(*b.PID)
	}
	if b.ContainerID != nil {
		in.ContainerID = ledger.ContainerID(strings.TrimSpace(*b.ContainerID))
	}
	var target string
	switch in.Kind {
	case action.KindKillProcess, action.KindFreezeProcess:
		if in.PID <= 1 || in.PID > math.MaxInt32 {
			return nil, errs.Invalid("Invalid PID", "PID must be between 2 and 2147483647.")
		}
		target = strconv.FormatUint(uint64(in.PID), 10)
	case action.KindPauseContainer, action.KindIsolateContainer:
		target = string(in.ContainerID)
		if !isHexContainerID(target) {
			return nil, errs.Invalid("Invalid container ID", "Container actions require a 12-64 character hexadecimal container ID.")
		}
	default:
		return nil, errs.Invalid("Unknown action kind", "Action kind is not supported.")
	}
	if strings.TrimSpace(in.Reason) == "" {
		return nil, fmt.Errorf("%w: response action requires a written reason", errs.ErrSealRequired)
	}
	subjects := []string{string(in.Kind) + ":" + target}
	if err := s.enforceFourEyesGate(ctx, "action-execute", "", subjects, b.FourEyesApprovalID); err != nil {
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
