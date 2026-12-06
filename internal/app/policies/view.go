package policies

import (
	"context"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/words"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// SchemaVersion identifies the policy schema bundled with this build.
const SchemaVersion = "1.8.0"

func (s *Service) Policy(ctx context.Context, name string) (PolicyView, error) {
	p, e, err := s.details(ctx, name)
	if err != nil {
		return PolicyView{}, err
	}
	return policyDetail(p, e), nil
}
func (s *Service) EnforcePreview(ctx context.Context, name string) (EnforceView, error) {
	p, e, err := s.details(ctx, name)
	if err != nil {
		return EnforceView{}, err
	}
	return enforcePreview(p, e, s.clock(), domainauth.OperatorName(ctx, s.o.Operator)), nil
}
func (s *Service) details(ctx context.Context, name string) (policy.Policy, observations, error) {
	p, err := s.Get(ctx, name)
	if err != nil {
		return p, observations{}, err
	}
	var entries []ledger.Entry
	if p.SameLoad() {
		err = s.uow.Read(ctx, func(r port.Repos) error {
			page, e := r.Entries().List(ctx, ledger.Query{Policy: name, Limit: 200})
			entries = page.Entries
			return e
		})
	}
	return p, matches(p, entries), err
}

func policyDetail(p policy.Policy, e observations) PolicyView {
	row := rowOf(p)
	v := PolicyView{Name: p.Name, Standing: row.Standing, Description: row.What, Memory: row.Memory, Meta: "Loaded outside Ometsuke; its text is not kept here"}
	if p.Copy != nil && (p.Status == nil || p.SameLoad()) {
		spec := p.Copy.Spec
		v.Meta = "TracingPolicy, " + quantity(uint64(len(spec.Hooks)), "hook", "hooks") + ", " + quantity(uint64(spec.Lines), "line", "lines")
		v.Text = spec.Text
	}
	v.CanEnforce, v.WhyNot = permission(p)
	v.Proof = proof(p)
	if p.Status != nil {
		for _, h := range p.Status.Hooks {
			attached := h.State == policy.HookLoaded
			tone := words.Warning
			if attached {
				tone = words.Success
			}
			v.Hooks = append(v.Hooks, Hook{Name: h.Description, Attached: attached, Tone: tone})
		}
	}
	var c policy.Counters
	if p.Status != nil {
		c = p.Status.Counters
	}
	title := "While it watched it would have acted " + quantity(c.HeldBack(), "time", "times")
	if p.Status != nil && p.Status.Mode == policy.Enforce {
		title = "Since it loaded it acted " + quantity(c.Acted(), "time", "times")
	}
	v.Would = History{Title: title, Rows: e.rows}
	return v
}
func permission(p policy.Policy) (bool, string) {
	ok, refusal := p.CanEnforce()
	switch refusal {
	case "no-copy":
		return false, "Ometsuke has no copy of its text, so it cannot check it. Load it from here first."
	case "no-actions":
		return false, "It has no action to enforce: it only records."
	case "not-loaded":
		return false, "It has not loaded in watch mode."
	case "hooks-missing":
		k, n := hookCounts(p)
		return false, fmt.Sprintf("%d of %d hooks attached: enforcing now would leave a gap.", k, n)
	case "not-watching":
		return false, "It is not watching: it is " + string(p.Standing()) + "."
	}
	return ok, ""
}
func day(t time.Time) string { return t.UTC().Format("2 January") }
func proof(p policy.Policy) []ProofStep {
	k, n := hookCounts(p)
	copy := p.Copy
	var rows []ProofStep
	for _, step := range p.Proof() {
		r := ProofStep{Done: step.Done, Note: "Not yet."}
		switch step.Kind {
		case "schema":
			r.Step = "The text matches the Tetragon " + SchemaVersion + " schema"
			switch {
			case copy == nil:
				r.Note = "No copy of the text is kept."
			case len(copy.Problems) > 0:
				r.Note = copy.Problems[0].Path + ": " + copy.Problems[0].Message
			case step.Done:
				r.Note = "Checked on " + day(copy.CheckedAt) + "."
			}
		case "loaded":
			r.Step = "It loaded in watch mode"
			if step.Done {
				r.Note = "State " + string(p.Status.State) + ", no error."
			} else if p.Status != nil {
				r.Note = "State " + string(p.Status.State) + "."
				if p.Status.Error != "" {
					r.Note += " " + p.Status.Error
				}
				if !p.SameLoad() {
					r.Note += " No load of this copy is verified."
				}
			}
		case "hooks":
			r.Step = "Every hook attached"
			r.Note = fmt.Sprintf("%d of %d. A missing hook would be a gap in coverage.", k, n)
		case "matched":
			r.Step = "It matched while it watched"
			r.Note = "Not yet: nothing has matched it."
			if step.Done && p.Status != nil {
				c := p.Status.Counters
				r.Note = quantity(c.Post, "event", "events") + "; " + quantity(c.HeldBack(), "action", "actions") + " held back."
			}
		case "sealed":
			r.Step = "A person sealed the switch to enforce"
			switch {
			case step.Done:
				r.Note = "Sealed on " + day(copy.Enforce.At) + " by " + copy.Enforce.By.Name + "."
			case p.SameLoad() && !copy.ResetAt.IsZero() && !copy.ResetSealAt.IsZero():
				r.Note = "Sealed on " + day(copy.ResetSealAt) + "; Tetragon restarted since, so it watches until it is sealed again."
			}
		}
		rows = append(rows, r)
	}
	return rows
}
