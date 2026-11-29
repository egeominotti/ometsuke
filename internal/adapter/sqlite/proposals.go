package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

type proposalRepo struct{ tx querier }

func (p proposalRepo) SavePolicyDraft(ctx context.Context, d proposal.PolicyDraft) error {
	if err := d.Check(); err != nil {
		return err
	}
	_, err := p.tx.ExecContext(ctx, `INSERT INTO agent_policy_drafts (name, agent_name, yaml, reason, created_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			agent_name = excluded.agent_name,
			yaml = excluded.yaml,
			reason = excluded.reason,
			created_at = excluded.created_at`,
		d.Name, d.AgentName, d.YAML, d.Reason, d.CreatedAt.UTC().UnixNano())
	if err != nil {
		return fmt.Errorf("save agent policy draft: %w", err)
	}
	return nil
}

func (p proposalRepo) GetPolicyDraft(ctx context.Context, name string) (proposal.PolicyDraft, error) {
	var d proposal.PolicyDraft
	var at int64
	err := p.tx.QueryRowContext(ctx, `SELECT name, agent_name, yaml, reason, created_at
		FROM agent_policy_drafts WHERE name = ?`, name).
		Scan(&d.Name, &d.AgentName, &d.YAML, &d.Reason, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return proposal.PolicyDraft{}, fmt.Errorf("%w: agent policy draft %q", errs.ErrNotFound, name)
	}
	if err != nil {
		return proposal.PolicyDraft{}, fmt.Errorf("read agent policy draft: %w", err)
	}
	d.CreatedAt = time.Unix(0, at).UTC()
	return d, nil
}

func (p proposalRepo) ListPolicyDrafts(ctx context.Context) ([]proposal.PolicyDraft, error) {
	rows, err := p.tx.QueryContext(ctx, `SELECT name, agent_name, yaml, reason, created_at
		FROM agent_policy_drafts ORDER BY created_at DESC, name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list agent policy drafts: %w", err)
	}
	defer rows.Close()
	var out []proposal.PolicyDraft
	for rows.Next() {
		var d proposal.PolicyDraft
		var at int64
		if err := rows.Scan(&d.Name, &d.AgentName, &d.YAML, &d.Reason, &at); err != nil {
			return nil, fmt.Errorf("scan agent policy draft: %w", err)
		}
		d.CreatedAt = time.Unix(0, at).UTC()
		out = append(out, d)
	}
	return out, rows.Err()
}

func (p proposalRepo) DeletePolicyDraft(ctx context.Context, name string) error {
	if _, err := p.tx.ExecContext(ctx, `DELETE FROM agent_policy_drafts WHERE name = ?`, name); err != nil {
		return fmt.Errorf("delete agent policy draft: %w", err)
	}
	return nil
}

func (p proposalRepo) AddCaseRecommendation(ctx context.Context, r proposal.CaseRecommendation) (proposal.CaseRecommendation, error) {
	if err := r.Check(); err != nil {
		return proposal.CaseRecommendation{}, err
	}
	err := p.tx.QueryRowContext(ctx, `INSERT INTO case_recommendations (case_id, agent_name, verdict, summary, created_at)
		VALUES (?, ?, ?, ?, ?) RETURNING id`,
		r.CaseID, r.AgentName, string(r.Verdict), r.Summary, r.CreatedAt.UTC().UnixNano()).Scan(&r.ID)
	if err != nil {
		return proposal.CaseRecommendation{}, fmt.Errorf("add case recommendation: %w", err)
	}
	return r, nil
}

func (p proposalRepo) ListCaseRecommendations(ctx context.Context, caseID int) ([]proposal.CaseRecommendation, error) {
	if caseID < 1 {
		return nil, errs.Invalid("Invalid case ID", "Case ID must be positive.")
	}
	rows, err := p.tx.QueryContext(ctx, `SELECT id, case_id, agent_name, verdict, summary, created_at
		FROM case_recommendations WHERE case_id = ? ORDER BY created_at DESC, id DESC`, caseID)
	if err != nil {
		return nil, fmt.Errorf("list case recommendations: %w", err)
	}
	defer rows.Close()
	var out []proposal.CaseRecommendation
	for rows.Next() {
		var r proposal.CaseRecommendation
		var verdict string
		var at int64
		if err := rows.Scan(&r.ID, &r.CaseID, &r.AgentName, &verdict, &r.Summary, &at); err != nil {
			return nil, fmt.Errorf("scan case recommendation: %w", err)
		}
		r.Verdict = proposal.Verdict(verdict)
		r.CreatedAt = time.Unix(0, at).UTC()
		out = append(out, r)
	}
	return out, rows.Err()
}
