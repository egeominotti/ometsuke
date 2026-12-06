package httpapi

import (
	"context"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func autonomyWire(v policies.AutonomyView) apitypes.AutonomyStateJSONResponse {
	out := apitypes.AutonomyStateJSONResponse{Revision: v.Revision, State: apitypes.AutonomyViewState(v.State), Scope: v.Scope, Operator: v.Operator, Reason: v.Reason, Detail: v.Detail, Target: v.Target, ObserverPolicy: v.ObserverPolicy, MonitorPolicy: v.MonitorPolicy, EnforcementPolicy: v.EnforcementPolicy, Model: v.Model, Withheld: v.Withheld, Blocked: v.Blocked, OperatorAvailable: v.OperatorAvailable, AgentConnected: v.AgentConnected, Capacity: v.Capacity, Saturated: v.Saturated, Targets: []apitypes.AutonomyTarget{}}
	for _, t := range v.Targets {
		out.Targets = append(out.Targets, apitypes.AutonomyTarget{Target: t.Target, State: apitypes.AutonomyTargetState(t.State), Detail: t.Detail, MonitorPolicy: t.MonitorPolicy, EnforcementPolicy: t.EnforcementPolicy, Model: t.Model, Withheld: t.Withheld, Blocked: t.Blocked})
	}
	return out
}
func (s *server) GetAutonomy(ctx context.Context, _ apitypes.GetAutonomyRequestObject) (apitypes.GetAutonomyResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading local hub autonomy controls"); err != nil {
		return nil, err
	}
	if s.autonomy == nil {
		return nil, notBuilt()
	}
	v, err := s.autonomy.View(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetAutonomy200JSONResponse{AutonomyStateJSONResponse: autonomyWire(v)}, nil
}
func (s *server) ChangeAutonomy(ctx context.Context, r apitypes.ChangeAutonomyRequestObject) (apitypes.ChangeAutonomyResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub autonomy changes"); err != nil {
		return nil, err
	}
	if s.autonomy == nil {
		return nil, notBuilt()
	}
	if r.Body == nil {
		return nil, errs.Invalid("Missing delegation", "Choose a directory and seal a change.")
	}
	q := r.Body
	change := policies.AutonomyChange{Revision: q.Revision, Action: string(q.Action), Scope: q.Scope, ConfirmScope: q.ConfirmScope, Reason: q.Reason}
	if q.Target != nil {
		change.Target = *q.Target
	}
	if q.ConfirmTarget != nil {
		change.ConfirmTarget = *q.ConfirmTarget
	}
	if change.Action == "approve" {
		if strings.TrimSpace(change.Scope) == "" || change.Scope != change.ConfirmScope {
			return nil, errs.Invalid("The directory confirmation does not match", "Type the exact canonical temporary directory.")
		}
		if strings.TrimSpace(change.Reason) == "" {
			return nil, errs.Invalid("Reason required", "State why autonomy enforcement is approved.")
		}
		subjects := []string{strings.TrimSpace(change.Scope), "autonomy:" + strings.TrimSpace(change.Scope)}
		if t := strings.TrimSpace(change.Target); t != "" {
			subjects = append([]string{t, t + ":" + strings.TrimSpace(change.Scope)}, subjects...)
		}
		if err := s.enforceFourEyesGate(ctx, "policy-enforce", "", subjects, fourEyesHeaderFromCtx(ctx)); err != nil {
			return nil, err
		}
	}
	v, err := s.autonomy.Change(ctx, change)
	if err != nil {
		return nil, err
	}
	return apitypes.ChangeAutonomy200JSONResponse{AutonomyStateJSONResponse: autonomyWire(v)}, nil
}
