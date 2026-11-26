package policies

import (
	"context"
	"strconv"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// Reconcile restores absent, previously managed copies after a connection
// opens. A same-name policy without the current binding is left alone.
func (s *Service) Reconcile(ctx context.Context, agent port.Agent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	socket, id := s.connection()
	a := session{Agent: agent, socket: socket, id: id}
	if s.check(a) != nil || ctx.Err() != nil {
		return
	}
	rows, err := a.Policies(ctx)
	if err != nil {
		s.log.Warn("policies: could not read what is loaded", "err", err)
		return
	}
	kept, err := s.copies(ctx)
	if err != nil {
		s.log.Warn("policies: could not read the kept copies", "err", err)
		return
	}
	var changes []policy.Copy
	var records []audit.Record
	var first string
	var reloaded int
	for _, c := range kept {
		if ctx.Err() != nil || s.check(a) != nil {
			break
		}
		name := c.Spec.Name
		if c.LoadedAt.IsZero() || c.Binding.Socket != a.socket || c.Binding.Hash != c.Hash {
			continue
		}
		if statusForName(rows, name) != nil {
			continue
		}
		prepared, err := s.schema.InWatch(c.Spec.Text)
		if err != nil {
			records = append(records, s.refusal(name, audit.RefusedReload, err))
			continue
		}
		next, actions, err := s.add(ctx, a, c, prepared)
		if err != nil {
			records = append(records, s.refusal(name, audit.RefusedReload, err))
			continue
		}
		records = append(records, actions...)
		if next.Enforce != nil {
			records = append(records, s.reset(&next))
		}
		changes = append(changes, next)
		if reloaded == 0 {
			first = name
		}
		reloaded++
	}
	if reloaded > 0 {
		records = append(records, audit.ByOmetsuke(s.clock(), audit.ActPolicyReload, first, strconv.Itoa(reloaded), "Kept copies were reloaded in watch mode"))
	}
	if len(records) == 0 {
		return
	}
	done, cancel := finishing(ctx)
	defer cancel()
	if err := s.uow.Do(done, func(r port.Repos) error {
		for _, c := range changes {
			if err := r.Policies().Put(done, c); err != nil {
				return err
			}
		}
		for _, record := range records {
			if _, err := r.Audit().Append(done, record); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		s.log.Warn("policies: could not keep the reconcile results", "err", err)
	}
}

func (s *Service) reset(c *policy.Copy) audit.Record {
	c.ResetAt = s.clock()
	c.ResetSealAt = c.Enforce.At
	c.Enforce = nil
	return audit.ByOmetsuke(c.ResetAt, audit.ActPolicyReset, c.Spec.Name, audit.ResetOnRestart, "Enforcing again needs a new seal")
}
