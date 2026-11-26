package assist

import (
	"context"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const sampleLimit = 64

func reading(format string, values ...any) fact {
	text := fmt.Sprintf(format, values...)
	return fact{public: text, label: text}
}

func (s *Service) facts(ctx context.Context, r port.Repos, q *Request) ([]fact, error) {
	if q.Section == "threats" || q.SignalID != "" {
		return threatFacts(ctx, r, q)
	}
	query := ledger.Query{Limit: sampleLimit}
	switch q.Section {
	case "overview", "events", "tree", "graphs", "health":
	case "policies":
		return watchFacts(ctx, r, q)
	case "decisions":
		return s.decisionFacts(ctx, r, q.CaseID)
	case "audit":
		return auditFacts(ctx, r)
	default:
		return nil, nil
	}
	var selected *ledger.Entry
	if q.Entry != "" {
		e, err := r.Entries().Get(ctx, q.Entry)
		if err != nil {
			return nil, err
		}
		selected = &e
		query.Process = e.Process.ExecID
		if q.Section == "events" {
			facts := eventFacts([]ledger.Entry{e})
			facts = append(facts, reading("The selected entry has %s severity.", e.Severity.String()))
			switch e.Hook {
			case "security_file_open":
				facts = append(facts, reading("The selected event was recorded at the file-open hook."))
			case "tcp_connect":
				facts = append(facts, reading("The selected event was recorded at the TCP connection hook."))
			}
			if e.Process.Container != "" {
				facts = append(facts, reading("The selected process has a recorded container association."))
			}
			return facts, nil
		}
	}
	page, err := r.Entries().List(ctx, query)
	if err != nil {
		return nil, err
	}
	es := page.Entries
	switch q.Section {
	case "graphs":
		// Drop counters are stored per UTC day, so use a shared midnight boundary.
		since := s.clock().UTC().Truncate(24 * time.Hour)
		reached, closed, toPerson, dropped, err := r.Evaluations().Counts(ctx, since)
		if err != nil {
			return nil, err
		}
		var facts []fact
		if reached == 0 && dropped == 0 {
			facts = append(facts, reading("No recorded graph evaluations or drops since 00:00 UTC today."))
		} else {
			facts = append(facts, reading("Since 00:00 UTC today, %d graph evaluations were recorded.", reached), reading("%d evaluations closed and %d were referred for human review in that period.", closed, toPerson), reading("%d evaluations were dropped in that period.", dropped))
		}
		selected, err := s.graphHelp(q)
		return append(facts, selected...), err
	case "health":
		totals, err := r.Loss().Totals(ctx, s.clock().Add(-24*time.Hour), time.Time{})
		if err != nil {
			return nil, err
		}
		if len(es) == 0 && len(totals) == 0 {
			return nil, nil
		}
		facts := make([]fact, 0, 4)
		if len(es) > 0 {
			facts = append(facts, completeness(es))
		}
		if len(totals) == 0 {
			return append(facts, reading("No increases in loss counters were recorded in the last 24 hours. Live sensor health requires a current reading.")), nil
		}
		for _, t := range totals {
			switch t.Stage {
			case "ring-buffer", "agent-queue", "process-data", "stream", "ledger":
				facts = append(facts, reading("The %s stage recorded a counter increase of %d in the last 24 hours.", t.Stage, t.Lost))
			}
		}
		return facts, nil
	}
	if len(es) == 0 {
		return nil, nil
	}
	switch q.Section {
	case "tree":
		processes, parents := map[ledger.ExecID]bool{}, map[ledger.ExecID]bool{}
		for _, e := range es {
			if e.Process.ExecID != "" {
				processes[e.Process.ExecID] = true
			}
			if e.Process.Parent != "" {
				parents[e.Process.Parent] = true
			}
		}
		context := "latest recorded entries"
		if selected != nil {
			context = "latest entries for the selected process"
		}
		return []fact{reading("The %d %s represent %d distinct processes and reference %d distinct parent processes.", len(es), context, len(processes), len(parents)), completeness(es)}, nil
	case "events":
		return eventFacts(es), nil
	default:
		high := 0
		for _, e := range es {
			if e.Severity >= ledger.SeverityHigh {
				high++
			}
		}
		return append([]fact{reading("Among the latest %d ledger entries, %d had high or critical severity.", len(es), high)}, eventFacts(es)...), nil
	}
}

func completeness(es []ledger.Entry) fact {
	missing := 0
	for _, e := range es {
		if len(e.Gaps) > 0 {
			missing++
		}
	}
	return reading("%d of the %d sampled entries report a data gap.", missing, len(es))
}

func eventFacts(es []ledger.Entry) []fact {
	var result []fact
	counts := map[ledger.Kind]int{}
	for _, e := range es {
		counts[e.Kind]++
	}
	for _, k := range ledger.AllKinds() {
		if n := counts[k]; n > 0 {
			result = append(result, reading("%d of %d sampled ledger entries have event kind %s.", n, len(es), k))
		}
	}
	return append(result, completeness(es))
}
