// Package proposals stores non-enforcing agent policy drafts and case
// recommendations with mandatory audit logging. It never seals a case or
// modifies kernel policies.
package proposals

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

// Service coordinates agent proposals (A-4/A-5).
type Service struct {
	uow    port.UnitOfWork
	schema port.PolicySchema
	clock  func() time.Time
}

// New builds a proposals service backed by uow and schema.
func New(uow port.UnitOfWork, schema port.PolicySchema, clock func() time.Time) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{uow: uow, schema: schema, clock: clock}
}

// ProposePolicy validates a monitor-first TracingPolicy submitted by an MCP
// agent, stores it as an unproven draft outside kept_policies, and records an
// attributed agent-proposal audit entry.
func (s *Service) ProposePolicy(ctx context.Context, agentName, yamlText, reason string) (proposal.PolicyDraft, []policy.Problem, error) {
	if s.schema == nil {
		return proposal.PolicyDraft{}, nil, errs.NotConfigured("Policy validator unavailable", "No policy schema validator is configured.")
	}
	if len(yamlText) > policy.MaxTextBytes {
		return proposal.PolicyDraft{}, nil, errs.Invalid("Policy too large", "A policy draft must be at most 256 KiB.")
	}
	spec, problems := s.schema.Parse(yamlText)
	if len(problems) > 0 {
		return proposal.PolicyDraft{}, problems, errs.Invalid("Policy draft failed schema validation", fmt.Sprintf("Found %d schema problem(s); fix them before proposing.", len(problems)))
	}
	if spec.DeclaredMode == policy.Enforce {
		return proposal.PolicyDraft{}, nil, errs.Invalid("Monitor mode required", "Agents may only propose monitor-mode drafts; switching to enforce requires a human seal after watch-mode proof.")
	}
	if !policy.ValidName(spec.Name) {
		return proposal.PolicyDraft{}, nil, errs.Invalid("Invalid policy name", fmt.Sprintf("Policy name %q must be a valid DNS label.", spec.Name))
	}
	watchText, err := s.schema.InWatch(yamlText)
	if err != nil {
		return proposal.PolicyDraft{}, nil, errs.Invalid("Could not prepare monitor-mode draft", err.Error())
	}
	now := s.clock().UTC()
	draft := proposal.PolicyDraft{
		Name:      spec.Name,
		AgentName: strings.TrimSpace(agentName),
		YAML:      watchText,
		Reason:    strings.TrimSpace(reason),
		CreatedAt: now,
	}
	if err := draft.Check(); err != nil {
		return proposal.PolicyDraft{}, nil, err
	}
	rec := audit.ByAgent(now, draft.AgentName, audit.ActAgentProposal, draft.Name, "policy-draft", draft.Reason)
	err = s.uow.Do(ctx, func(r port.Repos) error {
		if err := r.Proposals().SavePolicyDraft(ctx, draft); err != nil {
			return err
		}
		_, err := r.Audit().Append(ctx, rec)
		return err
	})
	if err != nil {
		return proposal.PolicyDraft{}, nil, err
	}
	return draft, nil, nil
}

// RecommendCase records an agent's non-binding recommendation on an existing
// case and appends an attributed agent-proposal audit record.
func (s *Service) RecommendCase(ctx context.Context, agentName string, caseID int, verdict proposal.Verdict, summary string) (proposal.CaseRecommendation, error) {
	now := s.clock().UTC()
	item := proposal.CaseRecommendation{
		CaseID:    caseID,
		AgentName: strings.TrimSpace(agentName),
		Verdict:   verdict,
		Summary:   strings.TrimSpace(summary),
		CreatedAt: now,
	}
	if err := item.Check(); err != nil {
		return proposal.CaseRecommendation{}, err
	}
	rec := audit.ByAgent(now, item.AgentName, audit.ActAgentProposal, strconv.Itoa(caseID), "case-recommendation:"+string(item.Verdict), item.Summary)
	var saved proposal.CaseRecommendation
	err := s.uow.Do(ctx, func(r port.Repos) error {
		if _, err := r.Cases().Get(ctx, caseID); err != nil {
			return err
		}
		var err error
		saved, err = r.Proposals().AddCaseRecommendation(ctx, item)
		if err != nil {
			return err
		}
		_, err = r.Audit().Append(ctx, rec)
		return err
	})
	if err != nil {
		return proposal.CaseRecommendation{}, err
	}
	return saved, nil
}

// ListPolicyDrafts returns all pending unproven agent policy drafts, newest first.
func (s *Service) ListPolicyDrafts(ctx context.Context) ([]proposal.PolicyDraft, error) {
	var out []proposal.PolicyDraft
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		out, err = r.Proposals().ListPolicyDrafts(ctx)
		return err
	})
	return out, err
}

// GetPolicyDraft returns one unproven agent policy draft by name.
func (s *Service) GetPolicyDraft(ctx context.Context, name string) (proposal.PolicyDraft, error) {
	var out proposal.PolicyDraft
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		out, err = r.Proposals().GetPolicyDraft(ctx, name)
		return err
	})
	return out, err
}

// ListCaseRecommendations returns all agent recommendations for caseID, newest first.
func (s *Service) ListCaseRecommendations(ctx context.Context, caseID int) ([]proposal.CaseRecommendation, error) {
	var out []proposal.CaseRecommendation
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		out, err = r.Proposals().ListCaseRecommendations(ctx, caseID)
		return err
	})
	return out, err
}
