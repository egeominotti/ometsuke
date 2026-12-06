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
	if s.viewer == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Ledger viewer is unavailable; cannot compute policy blast radius safely.")
		return
	}
	now := time.Now().UTC()
	cutoff := now.Add(-time.Duration(hours) * time.Hour)
	allowed, scoped := s.allowedNodeSet(r.Context())
	q := ledger.Query{
		From:   cutoff,
		Limit:  ledger.MaxLimit,
		Policy: name,
	}
	if scoped {
		q.AllowedNodes = allowedNodesList(allowed)
	}
	const (
		maxScanEntries = 5000
		maxPages       = 10
	)
	obs := make([]policy.BlastObservation, 0, 128)
	for pages := 0; pages < maxPages && len(obs) < maxScanEntries; pages++ {
		page, err := s.viewer.Entries(r.Context(), q)
		if err != nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, "Failed to query monitor-mode observations for blast radius: "+err.Error())
			return
		}
		entries := page.Entries
		if scoped {
			entries = filterEntriesByAllowedNodes(entries, allowed)
		}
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
			if len(obs) >= maxScanEntries {
				break
			}
		}
		if page.Next == nil || len(page.Entries) == 0 {
			break
		}
		q.Before = page.Next
	}
	writeEnterpriseJSON(w, http.StatusOK, policy.AnalyzeBlastRadius(now, name, hours, obs))
}
