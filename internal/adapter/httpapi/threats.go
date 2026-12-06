package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

func (s *server) ListThreatSignals(ctx context.Context, _ apitypes.ListThreatSignalsRequestObject) (apitypes.ListThreatSignalsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global threat signals"); err != nil {
		return nil, err
	}
	if s.assistant == nil {
		return nil, notBuilt()
	}
	r, err := s.assistant.Signals(ctx)
	if err != nil {
		return nil, err
	}
	out := apitypes.ListThreatSignals200JSONResponse{Scanned: r.Scanned, Window: r.Window, Total: r.Total, Signals: []apitypes.ThreatSignal{}}
	for _, f := range r.Signals[:min(12, len(r.Signals))] {
		v := apitypes.ThreatSignal{ID: f.ID(), Title: f.Title, Detail: f.Detail, Activity: apitypes.ThreatSignalActivity(f.Activity()), Target: f.Target, ObservedAt: f.At}
		if draft := f.SocketResponse(); draft != nil {
			v.ResponsePolicy = &apitypes.SignalResponsePolicy{Name: draft.Name, Text: draft.Text}
		}
		for i, id := range f.Entries {
			v.Evidence = append(v.Evidence, apitypes.ThreatReference{EntryID: string(id), Label: f.Labels[i]})
		}
		out.Signals = append(out.Signals, v)
	}
	return out, nil
}
