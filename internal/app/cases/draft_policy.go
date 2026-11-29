package cases

import (
	"context"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

// PolicyDraft is an unproven, monitor-first TracingPolicy generated locally
// from a case's recorded evidence (E-8). It is never loaded automatically.
type PolicyDraft struct {
	CaseID   int
	Name     string
	Title    string
	Summary  string
	Mode     string
	Standing string
	Activity string
	Target   string
	YAML     string
	Problems []policy.Problem
}

// DraftPolicy builds a schema-validated, monitor-first, unproven TracingPolicy
// YAML from the evidence attached to case id.
func (d *Desk) DraftPolicy(ctx context.Context, id int) (PolicyDraft, error) {
	if id < 1 {
		return PolicyDraft{}, errs.Invalid("Invalid case ID", "Case ID must be positive.")
	}
	var activity, target string
	err := d.uow.Read(ctx, func(r port.Repos) error {
		c, err := r.Cases().Get(ctx, id)
		if err != nil {
			return err
		}
		var fallbackActivity, fallbackTarget string
		for _, eid := range c.Evidence {
			e, err := r.Entries().Get(ctx, eid)
			if errors.Is(err, errs.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			a, t := ledger.WatchTarget(e)
			if t == "" {
				continue
			}
			// Prefer direct kprobe observations (file opens or TCP connect) over plain exec entries.
			if e.Kind == ledger.KindKprobe {
				activity, target = a, t
				return nil
			}
			if fallbackTarget == "" {
				fallbackActivity, fallbackTarget = a, t
			}
		}
		if fallbackTarget != "" {
			activity, target = fallbackActivity, fallbackTarget
			return nil
		}
		return errs.Conflict(
			"No observable binary or file path in case evidence",
			"This case does not carry a clean absolute executable or resolved file-open path that can bind a monitor-mode TracingPolicy.",
		)
	})
	if err != nil {
		return PolicyDraft{}, err
	}
	name := fmt.Sprintf("ometsuke-case-%04d-watch", id)
	yamlText, err := proposal.WatchPolicyYAML(name, activity, target)
	if err != nil {
		return PolicyDraft{}, err
	}
	var problems []policy.Problem
	if d.o.Schema != nil {
		_, problems = d.o.Schema.Parse(yamlText)
	}
	title := fmt.Sprintf("Watch connections from %s", target)
	summary := fmt.Sprintf("Monitor-first TracingPolicy drafted from case %04d to record tcp_connect calls from %s. Unproven until loaded in watch mode on Linux.", id, target)
	if activity == "files" {
		title = fmt.Sprintf("Watch file opens of %s", target)
		summary = fmt.Sprintf("Monitor-first TracingPolicy drafted from case %04d to record security_file_open calls for %s. Unproven until loaded in watch mode on Linux.", id, target)
	}
	return PolicyDraft{
		CaseID:   id,
		Name:     name,
		Title:    title,
		Summary:  summary,
		Mode:     "monitor",
		Standing: "unproven",
		Activity: activity,
		Target:   target,
		YAML:     yamlText,
		Problems: problems,
	}, nil
}
