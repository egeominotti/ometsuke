package assist

import (
	"context"
	"strconv"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

func auditFacts(ctx context.Context, r port.Repos) ([]fact, error) {
	rows, err := r.Audit().Newest(ctx, sampleLimit)
	if err != nil {
		return nil, err
	}
	var approved, rejected, machine int
	for _, row := range rows {
		switch row.Verdict {
		case audit.Approved:
			approved++
		case audit.Rejected:
			rejected++
		case audit.Machine:
			machine++
		}
	}
	return []fact{reading("Of the latest %d audit records, %d were approved, %d were rejected and %d were machine actions.", len(rows), approved, rejected, machine)}, nil
}

func (s *Service) decisionFacts(ctx context.Context, r port.Repos, id string) ([]fact, error) {
	if id == "" {
		reached, closed, human, _, err := r.Evaluations().Counts(ctx, s.clock().UTC().Truncate(24*time.Hour))
		if err != nil {
			return nil, err
		}
		return []fact{reading("Since 00:00 UTC today, %d graph evaluations were recorded, %d closed and %d resulted in human review.", reached, closed, human)}, nil
	}
	n, _ := strconv.Atoi(id) // checkContext verified the canonical decimal number.
	c, err := r.Cases().Get(ctx, n)
	if err != nil {
		return nil, err
	}
	facts := []fact{reading("The selected case has %d referenced evidence entries and %d recorded graph steps.", len(c.Evidence), len(c.Route.Hops))}
	switch c.State {
	case casework.Waiting:
		facts = append(facts, reading("The selected case is waiting for a person's decision."))
	case casework.Sealed:
		facts = append(facts, reading("The selected case is sealed."))
	}
	if c.Seal != nil && (c.Seal.Verdict == audit.Approved || c.Seal.Verdict == audit.Rejected) {
		facts = append(facts, reading("The recorded verdict on the case is %s.", c.Seal.Verdict))
	}
	return facts, nil
}
