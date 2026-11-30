package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func (s *server) handlePolicyBlastRadius(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	if !policy.LookupName(name) {
		writeEnterpriseErr(w, http.StatusBadRequest, "Invalid policy name.")
		return
	}
	hours := 168
	if raw := strings.TrimSpace(r.URL.Query().Get("hours")); raw != "" {
		if h, err := strconv.Atoi(raw); err == nil && h >= 1 && h <= 720 {
			hours = h
		}
	}
	var obs []policy.BlastObservation
	if s.viewer != nil {
		if page, err := s.viewer.Entries(r.Context(), ledger.Query{
			Limit:  ledger.MaxLimit,
			Policy: name,
		}); err == nil {
			entries := page.Entries
			if allowed, scoped := s.allowedNodeSet(r.Context()); scoped {
				entries = filterEntriesByAllowedNodes(entries, allowed)
			}
			obs = make([]policy.BlastObservation, 0, len(entries))
			for _, e := range entries {
				obs = append(obs, policy.BlastObservation{
					At:        e.At,
					Policy:    e.Policy,
					Node:      e.Node,
					Binary:    e.Process.Binary,
					PID:       e.Process.PID,
					Container: string(e.Process.Container),
					Args:      e.Process.Args,
					Action:    string(e.Action),
				})
			}
		}
	}
	writeEnterpriseJSON(w, http.StatusOK, policy.AnalyzeBlastRadius(time.Now().UTC(), name, hours, obs))
}
