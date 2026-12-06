package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

const metricsChainTTL = 30 * time.Second

type metricsChainCache struct {
	mu  sync.Mutex
	at  time.Time
	rep audit.ChainReport
}

func (s *server) cachedAuditChain(ctx context.Context) (audit.ChainReport, error) {
	s.metricsChain.mu.Lock()
	if !s.metricsChain.at.IsZero() && time.Since(s.metricsChain.at) < metricsChainTTL {
		rep := s.metricsChain.rep
		s.metricsChain.mu.Unlock()
		return rep, nil
	}
	s.metricsChain.mu.Unlock()
	rep, err := s.enterprise.VerifyAuditChain(ctx)
	if err != nil {
		return audit.ChainReport{}, err
	}
	s.metricsChain.mu.Lock()
	s.metricsChain.rep = rep
	s.metricsChain.at = time.Now()
	s.metricsChain.mu.Unlock()
	return rep, nil
}

type metricsFastReader interface {
	CountWatchlist(ctx context.Context) (int, error)
	CountFleetForensics(ctx context.Context) (int, error)
	LatestDFIRMeta(ctx context.Context) (riskScore, findingsCount int, ok bool, err error)
}

// handlePromMetrics exposes Ometsuke's own Prometheus text format 0.0.4 metrics on loopback.
// Independent read-only queries fan out in parallel to minimize scrape latency.
func (s *server) handlePromMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireGlobalScope(w, r, "tenant cluster scope forbids scraping global Prometheus metrics") {
		return
	}
	ctx := r.Context()
	var (
		hasWaiting, hasLost, hasPolicies, hasPosture           bool
		hasChain, hasDFIR, hasWatchlist, hasFleetDFIR, hasCost bool
		waitingVal                                             float64
		lostTotal                                              uint64
		policiesTotal, policiesEnforcing                       int
		postureScore, postureExposed                           int
		chainValid                                             float64
		chainRows                                              int
		dfirRisk, dfirFindings                                 int
		watchlistCount, fleetDFIRCount                         int
		budgetSpentUSD                                         float64
		wg                                                     sync.WaitGroup
	)

	if s.health != nil {
		wg.Go(func() {
			st := s.health.Status(ctx)
			if st.Waiting != nil {
				waitingVal = float64(*st.Waiting)
				hasWaiting = true
			}
			if rep, err := s.health.Report(ctx); err == nil {
				for _, stage := range rep.Stages {
					lostTotal += stage.Lost
				}
				hasLost = true
			}
		})
	}
	if s.policies != nil {
		wg.Go(func() {
			if pv, err := s.policies.View(ctx); err == nil {
				policiesTotal = len(pv.Rows)
				for _, row := range pv.Rows {
					if row.Standing == "enforcing" {
						policiesEnforcing++
					}
				}
				hasPolicies = true
			}
		})
	}
	if s.posture != nil {
		wg.Go(func() {
			p := s.posture()
			postureScore = p.Score
			postureExposed = p.Exposed
			hasPosture = true
		})
	}
	if s.enterprise != nil {
		wg.Go(func() {
			if chain, err := s.cachedAuditChain(ctx); err == nil {
				if chain.Valid {
					chainValid = 1.0
				}
				chainRows = chain.ChainedRows
				hasChain = true
			}
		})
		fast, hasFast := s.enterprise.(metricsFastReader)
		wg.Go(func() {
			if hasFast {
				if risk, findings, ok, err := fast.LatestDFIRMeta(ctx); err == nil && ok {
					dfirRisk = risk
					dfirFindings = findings
					hasDFIR = true
				}
				return
			}
			if latest, err := s.enterprise.LatestDFIRSnapshot(ctx); err == nil && latest != nil {
				dfirRisk = latest.RiskScore
				dfirFindings = latest.TotalFindings
				hasDFIR = true
			}
		})
		wg.Go(func() {
			if hasFast {
				if n, err := fast.CountWatchlist(ctx); err == nil {
					watchlistCount = n
					hasWatchlist = true
				}
				return
			}
			if wl, err := s.enterprise.ListWatchlist(ctx); err == nil {
				watchlistCount = len(wl)
				hasWatchlist = true
			}
		})
		wg.Go(func() {
			if hasFast {
				if n, err := fast.CountFleetForensics(ctx); err == nil {
					fleetDFIRCount = n
					hasFleetDFIR = true
				}
				return
			}
			if ff, err := s.enterprise.ListFleetForensics(ctx); err == nil {
				fleetDFIRCount = len(ff)
				hasFleetDFIR = true
			}
		})
	}
	if s.usage != nil {
		wg.Go(func() {
			if day, err := s.usage.Today(ctx); err == nil {
				budgetSpentUSD = float64(day.Spent) / 1_000_000.0
				hasCost = true
			}
		})
	}
	wg.Wait()

	var b strings.Builder
	b.Grow(1024)
	writeGauge := func(name, help string, val float64) {
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s gauge\n%s %g\n", name, help, name, name, val)
	}
	writeGauge("ometsuke_up", "Whether the Ometsuke control plane HTTP server is serving.", 1)
	if hasWaiting {
		writeGauge("ometsuke_cases_waiting", "Number of cases awaiting a human operator seal.", waitingVal)
	}
	if hasLost {
		writeGauge("ometsuke_events_lost_total", "Events reported lost across Tetragon and Ometsuke stages.", float64(lostTotal))
	}
	if hasPolicies {
		writeGauge("ometsuke_policies_managed_total", "Total TracingPolicies tracked by Ometsuke.", float64(policiesTotal))
		writeGauge("ometsuke_policies_enforcing", "Number of TracingPolicies currently enforcing.", float64(policiesEnforcing))
	}
	if hasPosture {
		writeGauge("ometsuke_hardening_score_percent", "Live CIS/KSPP host kernel hardening score percentage.", float64(postureScore))
		writeGauge("ometsuke_hardening_exposed_controls", "Count of exposed kernel hardening controls.", float64(postureExposed))
	}
	if hasChain {
		writeGauge("ometsuke_audit_chain_valid", "1 when the append-only audit SHA-256 hash chain is unbroken, 0 if tampered.", chainValid)
		writeGauge("ometsuke_audit_chain_rows", "Total hash-chained rows in the append-only audit log.", float64(chainRows))
	}
	if hasDFIR {
		writeGauge("ometsuke_dfir_risk_score", "Most recent host DFIR risk score (0-100).", float64(dfirRisk))
		writeGauge("ometsuke_dfir_findings_total", "Most recent host DFIR finding count.", float64(dfirFindings))
	}
	if hasWatchlist {
		writeGauge("ometsuke_watchlist_items_total", "Total operator-managed persistent IOC watchlist indicators.", float64(watchlistCount))
	}
	if hasFleetDFIR {
		writeGauge("ometsuke_fleet_nodes_reporting", "Number of fleet nodes reporting DFIR posture.", float64(fleetDFIRCount))
	}
	if hasCost {
		writeGauge("ometsuke_budget_spent_usd", "UTC daily model spend in USD.", budgetSpentUSD)
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}
