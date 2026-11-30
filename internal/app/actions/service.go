// Package actions executes explicitly sealed response actions (E-7) and records them in the audit log.
package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Executor performs a validated, human-sealed action on a process or container.
type Executor interface {
	Execute(ctx context.Context, req action.Request) (action.Outcome, error)
}

// Input is the API payload requesting a sealed response action.
type Input struct {
	CaseID      string
	Kind        action.Kind
	PID         uint32
	ContainerID ledger.ContainerID
	Reason      string
}

// Service validates seals, executes response actions and appends an audit record.
type Service struct {
	exec     Executor
	uow      port.UnitOfWork
	operator string
	now      func() time.Time
}

// New creates an actions Service.
func New(exec Executor, uow port.UnitOfWork, defaultOperator string, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{exec: exec, uow: uow, operator: defaultOperator, now: now}
}

// Execute builds an approved human seal, runs the action, and writes an append-only audit row.
func (s *Service) Execute(ctx context.Context, in Input) (action.Outcome, error) {
	op := domainauth.OperatorName(ctx, s.operator)
	seal, err := audit.NewSeal(audit.Operator(op), s.now().UTC(), audit.Approved, in.Reason, "")
	if err != nil {
		return action.Outcome{}, err
	}
	req := action.Request{
		CaseID:      in.CaseID,
		Kind:        in.Kind,
		PID:         in.PID,
		ContainerID: in.ContainerID,
		Seal:        seal,
	}
	outcome, execErr := s.exec.Execute(ctx, req)
	if s.uow != nil && (execErr == nil || outcome.Target != "") {
		detail := string(req.Kind)
		if outcome.Detail != "" {
			detail = outcome.Detail
		}
		rec := audit.Record{
			At:      seal.At,
			Actor:   seal.By,
			Verdict: seal.Verdict,
			Action:  audit.ActCaseAction,
			Subject: outcome.Target,
			Detail:  detail,
			Reason:  seal.Reason,
			Source:  seal.Source,
		}
		if rec.Subject == "" {
			rec.Subject = in.CaseID
		}
		auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		auditErr := s.uow.Do(auditCtx, func(r port.Repos) error {
			_, err := r.Audit().Append(auditCtx, rec)
			return err
		})
		cancel()
		if auditErr != nil {
			execErr = errors.Join(execErr, fmt.Errorf("record action audit: %w", auditErr))
		}
	}
	return outcome, execErr
}
