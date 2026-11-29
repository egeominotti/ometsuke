package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/catalog"
	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/gitops"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func gitOpsSpecsFromCatalog(cat *catalog.Store) func(packID string) []gitops.PolicySpec {
	return func(packID string) []gitops.PolicySpec {
		want := make(map[string]bool)
		for _, pk := range cat.Packs() {
			if pk.ID == packID {
				for _, id := range pk.PolicyIDs {
					want[id] = true
				}
			}
		}
		var specs []gitops.PolicySpec
		for _, p := range cat.Policies() {
			if len(want) == 0 || want[p.ID] {
				specs = append(specs, gitops.PolicySpec{ID: p.ID, Name: p.Name, YAML: p.YAML})
			}
		}
		return specs
	}
}

// runDFIRScheduler periodically captures host DFIR + hardening baselines and logs/audits drift.
func runDFIRScheduler(ctx context.Context, interval time.Duration, store *sqlite.Store, log *slog.Logger) {
	if interval <= 0 {
		return
	}
	runOnce := func() {
		now := time.Now().UTC()
		host, _ := os.Hostname()
		prev, _ := store.LatestDFIRSnapshot(ctx)
		raw := hostinfo.RunForensicsSweep(nil)
		curr := forensics.BuildSweepReport(now, raw, 0)
		diff := forensics.DiffSweeps(prev, curr)
		if _, err := store.SaveDFIRSnapshot(ctx, curr); err != nil {
			log.Warn("save scheduled dfir snapshot failed", "err", err)
			return
		}
		_, _ = store.SaveHardeningSnapshot(ctx, now, host, hostinfo.ReadPosture())
		if diff.HasBaseline && diff.DriftDetected {
			log.Warn("scheduled DFIR baseline drift detected", "host", host, "summary", diff.Summary, "risk_delta", diff.RiskDelta)
			_ = store.Do(ctx, func(r port.Repos) error {
				_, err := r.Audit().Append(ctx, audit.ByOmetsuke(
					now, audit.ActDFIRDrift, host,
					fmt.Sprintf("risk=%d delta=%+d", curr.RiskScore, diff.RiskDelta),
					diff.Summary,
				))
				return err
			})
		}
	}
	runOnce()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runOnce()
		}
	}
}

// runRetentionLoop prunes ledger entries older than retentionDays every 6 hours.
func runRetentionLoop(ctx context.Context, retentionDays int, store *sqlite.Store, log *slog.Logger) {
	if retentionDays <= 0 {
		return
	}
	prune := func() {
		cutoff := time.Now().UTC().Add(-time.Duration(retentionDays) * 24 * time.Hour)
		res, err := store.PruneLedgerBefore(ctx, cutoff, "")
		if err != nil {
			log.Warn("scheduled ledger retention prune failed", "err", err)
			return
		}
		if res.DeletedCount > 0 {
			log.Info("pruned expired ledger entries", "deleted", res.DeletedCount, "cutoff", cutoff.Format(time.RFC3339))
		}
	}
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			prune()
		}
	}
}

// watchlistPublisher wraps a port.Publisher and checks each live entry against the persistent IOC watchlist.
type watchlistPublisher struct {
	next  port.Publisher
	store *sqlite.Store
	log   *slog.Logger

	mu        sync.Mutex
	items     []forensics.WatchlistItem
	refreshed time.Time
}

func (w *watchlistPublisher) Publish(e ledger.Entry) {
	w.next.Publish(e)
	items := w.cachedItems()
	if len(items) == 0 {
		return
	}
	hits := forensics.MatchEntryAgainstWatchlist(e, items)
	for _, h := range hits {
		w.log.Warn("realtime IOC watchlist match", "rule", h.RuleID, "indicator", h.Indicator, "subject", h.Subject)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = w.store.Do(ctx, func(r port.Repos) error {
			_, err := r.Audit().Append(ctx, audit.ByOmetsuke(
				time.Now().UTC(), audit.ActWatchlistHit, h.Indicator, h.Subject, h.Title,
			))
			return err
		})
		cancel()
	}
}

func (w *watchlistPublisher) cachedItems() []forensics.WatchlistItem {
	w.mu.Lock()
	defer w.mu.Unlock()
	if time.Since(w.refreshed) < 30*time.Second {
		return w.items
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if list, err := w.store.ListWatchlist(ctx); err == nil {
		w.items = list
		w.refreshed = time.Now()
	}
	return w.items
}
