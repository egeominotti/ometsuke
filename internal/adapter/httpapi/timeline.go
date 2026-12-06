package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) ListIncidentTimelines(ctx context.Context, _ apitypes.ListIncidentTimelinesRequestObject) (apitypes.ListIncidentTimelinesResponseObject, error) {
	allowed, scoped := s.allowedNodeSet(ctx)
	q := ledger.Query{Limit: ledger.MaxLimit}
	if scoped {
		q.AllowedNodes = allowedNodesList(allowed)
	}
	page, err := s.viewer.Entries(ctx, q)
	if err != nil {
		return nil, err
	}
	entries := page.Entries
	if scoped {
		entries = filterEntriesByAllowedNodes(entries, allowed)
	}
	containers, err := s.viewer.Containers(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[ledger.ContainerID]string, len(containers))
	for _, c := range containers {
		if c.Name != "" {
			names[c.ID] = c.Name
		}
	}
	stories := ledger.BuildIncidentTimelines(entries, names)
	out := make([]apitypes.IncidentStory, 0, len(stories))
	for _, st := range stories {
		evs := make([]apitypes.TimelineEvent, 0, len(st.Events))
		for _, ev := range st.Events {
			evs = append(evs, apitypes.TimelineEvent{
				EntryID:     ev.EntryID,
				At:          ev.At,
				Binary:      ev.Binary,
				Hook:        ev.Hook,
				Policy:      ev.Policy,
				Target:      ev.Target,
				TechniqueID: ev.TechniqueID,
				Technique:   ev.Technique,
				Tactic:      ev.Tactic,
				Summary:     ev.Summary,
			})
		}
		out = append(out, apitypes.IncidentStory{
			ID:             st.ID,
			Scope:          st.Scope,
			ScopeKind:      apitypes.IncidentStoryScopeKind(st.ScopeKind),
			Node:           st.Node,
			ContainerID:    st.ContainerID,
			Severity:       apitypes.IncidentStorySeverity(st.Severity),
			FirstAt:        st.FirstAt,
			LastAt:         st.LastAt,
			Tactics:        st.Tactics,
			Techniques:     st.Techniques,
			Events:         evs,
			MarkdownReport: st.MarkdownReport,
		})
	}
	return apitypes.ListIncidentTimelines200JSONResponse{
		Scanned: len(entries),
		Stories: out,
	}, nil
}
