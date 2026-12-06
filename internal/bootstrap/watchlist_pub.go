package bootstrap

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const (
	watchlistQueueCap   = 256
	watchlistRefreshTTL = 30 * time.Second
	watchlistErrBackoff = 5 * time.Second
	watchlistCooldown   = 60 * time.Second
)

// watchlistPublisher wraps a port.Publisher and checks each live entry against the persistent
// IOC watchlist without performing synchronous SQLite audit writes on the live ingest hot path.
type watchlistPublisher struct {
	next  port.Publisher
	store *sqlite.Store
	log   *slog.Logger
	hits  chan forensics.IOCMatch

	mu        sync.Mutex
	items     []forensics.WatchlistItem
	nextLoad  time.Time
	loading   bool
	cooldowns map[string]time.Time
}

func newWatchlistPublisher(next port.Publisher, store *sqlite.Store, log *slog.Logger) *watchlistPublisher {
	return &watchlistPublisher{
		next:      next,
		store:     store,
		log:       log,
		hits:      make(chan forensics.IOCMatch, watchlistQueueCap),
		cooldowns: make(map[string]time.Time),
	}
}

func (w *watchlistPublisher) Publish(e ledger.Entry) {
	w.next.Publish(e)
	items := w.cachedItems()
	if len(items) == 0 {
		return
	}
	for _, h := range forensics.MatchEntryAgainstWatchlist(e, items) {
		if !w.shouldAudit(h.Indicator + "|" + h.Subject) {
			continue
		}
		select {
		case w.hits <- h:
		default:
			w.log.Warn("realtime IOC watchlist audit queue full; dropping duplicate hit", "rule", h.RuleID, "indicator", h.Indicator)
		}
	}
}

func (w *watchlistPublisher) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case h := <-w.hits:
			w.log.Warn("realtime IOC watchlist match", "rule", h.RuleID, "indicator", h.Indicator, "subject", h.Subject)
			actx, cancel := context.WithTimeout(ctx, 2*time.Second)
			_ = w.store.Do(actx, func(r port.Repos) error {
				_, err := r.Audit().Append(actx, audit.ByOmetsuke(
					time.Now().UTC(), audit.ActWatchlistHit, h.Indicator, h.Subject, h.Title,
				))
				return err
			})
			cancel()
		}
	}
}

func (w *watchlistPublisher) shouldAudit(key string) bool {
	now := time.Now()
	w.mu.Lock()
	defer w.mu.Unlock()
	if until, ok := w.cooldowns[key]; ok && now.Before(until) {
		return false
	}
	if len(w.cooldowns) > 1024 {
		for k, u := range w.cooldowns {
			if !now.Before(u) {
				delete(w.cooldowns, k)
			}
		}
		if len(w.cooldowns) > 1024 {
			clear(w.cooldowns)
		}
	}
	w.cooldowns[key] = now.Add(watchlistCooldown)
	return true
}

func (w *watchlistPublisher) cachedItems() []forensics.WatchlistItem {
	now := time.Now()
	w.mu.Lock()
	if now.Before(w.nextLoad) || w.loading {
		items := w.items
		w.mu.Unlock()
		return items
	}
	w.loading = true
	prev := w.items
	w.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	list, err := w.store.ListWatchlist(ctx)
	cancel()

	w.mu.Lock()
	w.loading = false
	if err == nil {
		w.items = list
		w.nextLoad = time.Now().Add(watchlistRefreshTTL)
	} else {
		w.nextLoad = time.Now().Add(watchlistErrBackoff)
		list = prev
	}
	w.mu.Unlock()
	return list
}
