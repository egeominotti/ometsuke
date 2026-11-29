package apitypes

import (
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

func FromPolicyDraftList(drafts []proposal.PolicyDraft) PolicyDraftList {
	return PolicyDraftList{
		Drafts: mapped(drafts, func(d proposal.PolicyDraft) PolicyDraft {
			return PolicyDraft{
				Name:      d.Name,
				AgentName: d.AgentName,
				Yaml:      d.YAML,
				Reason:    d.Reason,
				Standing:  PolicyDraftStandingUnproven,
				Mode:      PolicyDraftModeMonitor,
				CreatedAt: d.CreatedAt,
			}
		}),
	}
}

func FromCaseRecommendationList(recs []proposal.CaseRecommendation) CaseRecommendationList {
	return CaseRecommendationList{
		Recommendations: mapped(recs, func(r proposal.CaseRecommendation) CaseRecommendation {
			return CaseRecommendation{
				ID:        r.ID,
				CaseID:    r.CaseID,
				AgentName: r.AgentName,
				Verdict:   CaseRecommendationVerdict(r.Verdict),
				Summary:   r.Summary,
				CreatedAt: r.CreatedAt,
			}
		}),
	}
}

func FromCasePolicyDraft(d cases.PolicyDraft) CasePolicyDraft {
	return CasePolicyDraft{
		CaseID:   d.CaseID,
		Name:     d.Name,
		Title:    d.Title,
		Summary:  d.Summary,
		Mode:     CasePolicyDraftModeMonitor,
		Standing: CasePolicyDraftStandingUnproven,
		Activity: CasePolicyDraftActivity(d.Activity),
		Target:   d.Target,
		Yaml:     d.YAML,
		Problems: mapped(d.Problems, func(p policy.Problem) PolicyProblem {
			return PolicyProblem{Path: p.Path, Message: p.Message}
		}),
	}
}
