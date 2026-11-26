package apitypes

import (
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// project maps required arrays to a JSON array even when the source is empty.
func project[A, B any](in []A, convert func(A) B) []B {
	out := make([]B, 0, len(in))
	for _, item := range in {
		out = append(out, convert(item))
	}
	return out
}
func FromPolicies(v policies.ListView) Policies {
	return Policies{Summary: FromSentence(v.Summary), Rows: project(v.Rows, func(r policies.Row) PolicyRow {
		return PolicyRow{Name: r.Name, Standing: r.Standing, What: r.What, Hooks: r.Hooks, HookNote: r.HookNote, HookTone: Tone(r.HookTone), Did: r.Did, Memory: r.Memory, Next: PolicyTarget(r.Next)}
	})}
}
func FromPoliciesOverview(v policies.Overview) PoliciesOverview {
	return PoliciesOverview{Clause: FromSentence(v.Clause), Rows: project(v.Rows, func(r policies.OverviewRow) PolicySummaryRow {
		return PolicySummaryRow{Name: r.Name, To: r.To, Mode: r.Mode, Note: r.Note}
	})}
}
func FromPolicy(v policies.PolicyView) PolicyView {
	out := PolicyView{Name: v.Name, Standing: v.Standing, Description: v.Description, Meta: v.Meta, Text: v.Text, Memory: v.Memory, CanEnforce: v.CanEnforce,
		Hooks: project(v.Hooks, func(h policies.Hook) PolicyViewHook {
			return PolicyViewHook{Name: h.Name, Attached: h.Attached, Tone: Tone(h.Tone)}
		}),
		Proof: project(v.Proof, func(p policies.ProofStep) PolicyProofStep {
			return PolicyProofStep{Step: p.Step, Note: p.Note, Done: p.Done}
		}),
		Would: PolicyHistory{Title: v.Would.Title, Rows: project(v.Would.Rows, func(m policies.Match) PolicyMatch { return PolicyMatch{At: m.At.UTC(), Command: m.Command} })}}
	if v.WhyNot != "" {
		out.WhyNot = &v.WhyNot
	}
	return out
}
func FromPreview(v policies.EnforceView) PolicyEnforcePreview {
	out := PolicyEnforcePreview{Name: v.Name, Effect: v.Effect, SealedAs: v.SealedAs, CanEnforce: v.CanEnforce, CanWatch: v.CanWatch, Facts: project(v.Facts, func(f policies.Fact) PolicyFact { return PolicyFact(f) })}
	if v.WhyNot != "" {
		out.WhyNot = &v.WhyNot
	}
	if w := v.Warning; w != nil {
		out.Warning = &PolicyWarning{Title: w.Title, Advice: w.Advice, Rows: project(w.Rows, func(p policies.Program) PolicyProgram { return PolicyProgram(p) })}
	}
	return out
}
func FromPolicyValidation(name string, ps []policy.Problem, operator string) PolicyValidation {
	return PolicyValidation{Name: name, SealedAs: operator, SchemaVersion: policies.SchemaVersion, Problems: project(ps, func(p policy.Problem) PolicyProblem { return PolicyProblem{Path: p.Path, Message: p.Message} })}
}
