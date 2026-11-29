package httpapi

import (
	"fmt"
	"net/http"
	"strings"
)

// handlePromMetrics exposes Ometsuke's own Prometheus text format 0.0.4 metrics on loopback.
func (s *server) handlePromMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	var b strings.Builder
	writeGauge := func(name, help string, val float64) {
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s gauge\n%s %g\n", name, help, name, name, val)
	}

	writeGauge("ometsuke_up", "Whether the Ometsuke control plane HTTP server is serving.", 1)

	if s.health != nil {
		st := s.health.Status(ctx)
		if st.Waiting != nil {
			writeGauge("ometsuke_cases_waiting", "Number of cases awaiting a human operator seal.", float64(*st.Waiting))
		}
		if rep, err := s.health.Report(ctx); err == nil {
			var lost uint64
			for _, stage := range rep.Stages {
				lost += stage.Lost
			}
			writeGauge("ometsuke_events_lost_total", "Events reported lost across Tetragon and Ometsuke stages.", float64(lost))
		}
	}
	if s.policies != nil {
		if pv, err := s.policies.View(ctx); err == nil {
			enforcing := 0
			for _, row := range pv.Rows {
				if row.Standing == "enforcing" {
					enforcing++
				}
			}
			writeGauge("ometsuke_policies_managed_total", "Total TracingPolicies tracked by Ometsuke.", float64(len(pv.Rows)))
			writeGauge("ometsuke_policies_enforcing", "Number of TracingPolicies currently enforcing.", float64(enforcing))
		}
	}
	if s.posture != nil {
		p := s.posture()
		writeGauge("ometsuke_hardening_score_percent", "Live CIS/KSPP host kernel hardening score percentage.", float64(p.Score))
		writeGauge("ometsuke_hardening_exposed_controls", "Count of exposed kernel hardening controls.", float64(p.Exposed))
	}
	if s.enterprise != nil {
		if chain, err := s.enterprise.VerifyAuditChain(ctx); err == nil {
			valid := 0.0
			if chain.Valid {
				valid = 1.0
			}
			writeGauge("ometsuke_audit_chain_valid", "1 when the append-only audit SHA-256 hash chain is unbroken, 0 if tampered.", valid)
			writeGauge("ometsuke_audit_chain_rows", "Total hash-chained rows in the append-only audit log.", float64(chain.ChainedRows))
		}
		if latest, err := s.enterprise.LatestDFIRSnapshot(ctx); err == nil && latest != nil {
			writeGauge("ometsuke_dfir_risk_score", "Most recent host DFIR risk score (0-100).", float64(latest.RiskScore))
			writeGauge("ometsuke_dfir_findings_total", "Most recent host DFIR finding count.", float64(latest.TotalFindings))
		}
		if wl, err := s.enterprise.ListWatchlist(ctx); err == nil {
			writeGauge("ometsuke_watchlist_items_total", "Total operator-managed persistent IOC watchlist indicators.", float64(len(wl)))
		}
		if ff, err := s.enterprise.ListFleetForensics(ctx); err == nil {
			writeGauge("ometsuke_fleet_nodes_reporting", "Number of fleet nodes reporting DFIR posture.", float64(len(ff)))
		}
	}
	if s.usage != nil {
		if day, err := s.usage.Today(ctx); err == nil {
			writeGauge("ometsuke_budget_spent_usd", "UTC daily model spend in USD.", float64(day.Spent)/1_000_000.0)
		}
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}
