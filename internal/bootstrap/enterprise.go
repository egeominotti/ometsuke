package bootstrap

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/catalog"
	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/s3worm"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/gitops"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type wormPusherAdapter struct {
	up *s3worm.Uploader
}

func (a wormPusherAdapter) Configured() bool { return a.up.Configured() }
func (a wormPusherAdapter) Push(ctx context.Context, archiveBytes []byte, now time.Time) (any, error) {
	return a.up.Push(ctx, archiveBytes, now)
}
func (a wormPusherAdapter) StatusSnapshot() any { return a.up.Status() }

func wireWORMPusher(cfg EnterpriseConfig) (*s3worm.Uploader, httpapi.WORMPusher) {
	if cfg.WORMS3Endpoint == "" || cfg.WORMS3Bucket == "" {
		return nil, nil
	}
	up := s3worm.New(s3worm.Config{
		Endpoint:      cfg.WORMS3Endpoint,
		Bucket:        cfg.WORMS3Bucket,
		Region:        cfg.WORMS3Region,
		Prefix:        cfg.WORMS3Prefix,
		AccessKey:     cfg.WORMS3AccessKey.Reveal(),
		SecretKey:     cfg.WORMS3SecretKey.Reveal(),
		RetentionDays: cfg.WORMS3Retention,
	})
	return up, wormPusherAdapter{up: up}
}

func buildScheduledWORMArchive(ctx context.Context, aud app.Audit, store *sqlite.Store, seed []byte) ([]byte, error) {
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("ed25519 signing seed required for scheduled WORM archive")
	}
	now := time.Now().UTC()
	var jsonl bytes.Buffer
	recordCount := 0
	if aud != nil {
		if err := aud.Export(ctx, &jsonl); err != nil {
			return nil, fmt.Errorf("export audit for WORM archive: %w", err)
		}
		recordCount = bytes.Count(jsonl.Bytes(), []byte{'\n'})
	}
	chain, err := store.VerifyAuditChain(ctx)
	if err != nil {
		return nil, fmt.Errorf("verify audit chain for WORM archive: %w", err)
	}
	if !chain.Valid {
		return nil, fmt.Errorf("refusing to certify tampered audit chain in WORM archive")
	}
	chainJSON, err := json.MarshalIndent(chain, "", "  ")
	if err != nil {
		return nil, err
	}
	jSum := sha256.Sum256(jsonl.Bytes())
	cSum := sha256.Sum256(chainJSON)
	manifestJSON, err := json.MarshalIndent(map[string]any{
		"schema":              "ometsuke.worm-audit.v1",
		"generated_at":        now.Format(time.RFC3339),
		"s3_object_lock_mode": "COMPLIANCE",
		"record_count":        recordCount,
		"audit_chain_valid":   chain.Valid,
		"audit_head_hash":     chain.HeadHash,
		"files": map[string]string{
			"audit-records.jsonl": hex.EncodeToString(jSum[:]),
			"chain-proof.json":    hex.EncodeToString(cSum[:]),
		},
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal worm manifest: %w", err)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pubHex := hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	sigHex := hex.EncodeToString(ed25519.Sign(priv, manifestJSON))
	sigDoc, err := json.MarshalIndent(map[string]string{"algorithm": "ed25519", "public_key": pubHex, "signature": sigHex}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal worm signature: %w", err)
	}
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name string
		data []byte
	}{
		{"audit-records.jsonl", jsonl.Bytes()},
		{"chain-proof.json", chainJSON},
		{"worm-manifest.json", manifestJSON},
		{"manifest.sig.json", sigDoc},
	} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o600, Size: int64(len(f.data)), ModTime: now}); err != nil {
			return nil, fmt.Errorf("write worm header %s: %w", f.name, err)
		}
		if _, err := tw.Write(f.data); err != nil {
			return nil, fmt.Errorf("write worm file %s: %w", f.name, err)
		}
	}
	if err := tw.Close(); err != nil {
		return nil, fmt.Errorf("close worm tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		return nil, fmt.Errorf("close worm gzip: %w", err)
	}
	return out.Bytes(), nil
}

func gitOpsSpecsFromCatalog(cat *catalog.Store) func(packID string) []gitops.PolicySpec {
	return func(packID string) []gitops.PolicySpec {
		want := make(map[string]bool)
		found := false
		for _, pk := range cat.Packs() {
			if pk.ID == packID {
				found = true
				for _, id := range pk.PolicyIDs {
					want[id] = true
				}
				break
			}
		}
		if !found {
			return nil
		}
		var specs []gitops.PolicySpec
		for _, p := range cat.Policies() {
			if want[p.ID] {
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
