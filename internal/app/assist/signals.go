package assist

import (
	"context"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type SignalView struct {
	ledger.ThreatSignal
	Title, Detail string
	Labels        []string
}
type SignalReport struct {
	Scanned, Window, Total int
	Signals                []SignalView
}

func signalView(s ledger.ThreatSignal) SignalView {
	v := SignalView{ThreatSignal: s}
	switch s.Kind {
	case ledger.SignalTemporaryTCP:
		v.Title = "Temporary executable followed by a TCP connection attempt"
		v.Detail = "The ledger recorded a program start in a temporary directory and a later TCP connect hook for the same execution on the same host. Verify the program’s origin and expected network use. The hook alone does not establish a successful connection."
		v.Labels = []string{"Program start", "TCP connect observation"}
	case ledger.SignalCredentialOpen:
		v.Title = "File-open observation for a protected account database"
		v.Detail = "A file-open hook named a system credential database. Identify the process and check whether its access was expected. Legitimate account services can produce this observation."
		v.Labels = []string{"File-open observation"}
	case ledger.SignalTemporaryExec:
		v.Title = "Program started from a temporary directory"
		v.Detail = "The ledger recorded a program start under a temporary directory. Check its parent and origin. This signal alone does not establish malicious activity or network use."
		v.Labels = []string{"Program start"}
	}
	return v
}

func recentSignals(ctx context.Context, r port.Repos) (SignalReport, error) {
	page, err := r.Entries().List(ctx, ledger.Query{Limit: watchWindow})
	if err != nil {
		return SignalReport{}, err
	}
	signals := ledger.ThreatSignals(page.Entries)
	out := SignalReport{Scanned: len(page.Entries), Window: watchWindow, Total: len(signals)}
	for _, s := range signals {
		out.Signals = append(out.Signals, signalView(s))
	}
	return out, nil
}
func (s *Service) Signals(ctx context.Context) (SignalReport, error) {
	var out SignalReport
	err := s.store.Read(ctx, func(r port.Repos) (err error) { out, err = recentSignals(ctx, r); return err })
	return out, err
}
func threatFacts(ctx context.Context, r port.Repos, q *Request) ([]fact, error) {
	report, err := recentSignals(ctx, r)
	if err != nil {
		return nil, err
	}
	if q.SignalID == "" {
		facts := []fact{reading("The latest %d of up to %d ledger entries contain %d review signals under these rules. A clean sample does not establish host safety.", report.Scanned, report.Window, report.Total)}
		for _, kind := range []ledger.SignalKind{ledger.SignalTemporaryTCP, ledger.SignalCredentialOpen, ledger.SignalTemporaryExec} {
			n := 0
			for _, s := range report.Signals {
				if s.Kind == kind {
					n++
				}
			}
			if n > 0 {
				facts = append(facts, reading("%d signals: %s.", n, signalView(ledger.ThreatSignal{Kind: kind}).Title))
			}
		}
		return facts, nil
	}
	for _, s := range report.Signals {
		if s.ID() != q.SignalID {
			continue
		}
		first := fact{public: s.Detail, label: s.Detail + " Local target: " + s.Target}
		if q.DraftPolicy {
			first.public += " The supported monitoring candidate is an exact " + s.Activity() + " watch on that observed target."
			first.draft = watchDraft(s.Activity(), s.Target)
		}
		facts := []fact{first}
		for i, id := range s.Entries {
			label := s.Labels[i]
			facts = append(facts, fact{public: label + " appears in the local ledger.", label: fmt.Sprintf("%s · ledger entry %s", label, id)})
		}
		return facts, nil
	}
	return nil, errs.Conflict("The selected evidence has changed or left the current window", "Refresh Threat signals to review the latest observations.")
}
