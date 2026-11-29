package sqlite_test

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestAuditHashChainSnapshotsWatchlistFleetAndRetention(t *testing.T) {
	dir := t.TempDir()
	store, err := sqlite.Open(filepath.Join(dir, "ometsuke.db"), nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	ctx := t.Context()
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	// 1. Append chained audit rows and verify hash chain.
	if err := store.Do(ctx, func(r port.Repos) error {
		if _, err := r.Audit().Append(ctx, audit.ByOmetsuke(t0, audit.ActConnect, "unix:///t.sock", "", "connected")); err != nil {
			return err
		}
		_, err := r.Audit().Append(ctx, audit.ByOmetsuke(t0.Add(time.Second), audit.ActPolicyReload, "ometsuke-x", "1", "reloaded"))
		return err
	}); err != nil {
		t.Fatalf("append audit: %v", err)
	}
	chain, err := store.VerifyAuditChain(ctx)
	if err != nil || !chain.Valid || chain.ChainedRows != 2 {
		t.Fatalf("VerifyAuditChain = %+v, err=%v", chain, err)
	}

	// 2. Save & list DFIR and hardening snapshots.
	rep := forensics.BuildSweepReport(t0, forensics.RawHostSweep{Hostname: "node-a", Live: true, LoadedModules: 12}, 3)
	meta, err := store.SaveDFIRSnapshot(ctx, rep)
	if err != nil || meta.ID < 1 {
		t.Fatalf("SaveDFIRSnapshot: %v", err)
	}
	list, err := store.ListDFIRSnapshots(ctx, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListDFIRSnapshots: len=%d err=%v", len(list), err)
	}
	latest, err := store.LatestDFIRSnapshot(ctx)
	if err != nil || latest == nil || latest.Hostname != "node-a" {
		t.Fatalf("LatestDFIRSnapshot: %+v err=%v", latest, err)
	}
	if _, err := store.SaveHardeningSnapshot(ctx, t0, "node-a", hardening.Report{Score: 80, Hardened: 8, Exposed: 2}); err != nil {
		t.Fatalf("SaveHardeningSnapshot: %v", err)
	}
	hList, err := store.ListHardeningSnapshots(ctx, 10)
	if err != nil || len(hList) != 1 || hList[0].ScorePercent != 80 {
		t.Fatalf("ListHardeningSnapshots: %+v err=%v", hList, err)
	}

	// 3. Persistent IOC watchlist upsert/list/delete.
	saved, err := store.UpsertWatchlist(ctx, []forensics.WatchlistItem{
		{Kind: "ip", Value: "203.0.113.55", Label: "Known C2", Severity: "critical", MITRE: "T1071"},
	})
	if err != nil || len(saved) != 1 {
		t.Fatalf("UpsertWatchlist: %v", err)
	}
	wl, err := store.ListWatchlist(ctx)
	if err != nil || len(wl) != 1 || wl[0].Value != "203.0.113.55" {
		t.Fatalf("ListWatchlist: %+v err=%v", wl, err)
	}
	if deleted, err := store.DeleteWatchlistItem(ctx, saved[0].ID); err != nil || !deleted {
		t.Fatalf("DeleteWatchlistItem: deleted=%v err=%v", deleted, err)
	}

	// 4. Fleet forensics storage.
	if err := store.UpsertFleetForensics(ctx, sqlite.FleetNodeForensics{
		NodeID: "edge-1", Hostname: "edge-1", UpdatedAt: t0, DFIRRiskScore: 35, HardeningScore: 90, Sweep: rep,
	}); err != nil {
		t.Fatalf("UpsertFleetForensics: %v", err)
	}
	ff, err := store.ListFleetForensics(ctx)
	if err != nil || len(ff) != 1 || ff[0].NodeID != "edge-1" {
		t.Fatalf("ListFleetForensics: %+v err=%v", ff, err)
	}

	// 5. Retention archive & prune old ledger entries without touching newer ones.
	if err := store.Do(ctx, func(r port.Repos) error {
		if _, err := r.Entries().Add(ctx, ledger.Entry{ID: "e-old", At: t0, Kind: ledger.KindExec, Severity: ledger.SeverityLow, Process: ledger.ProcessRef{ExecID: "p1", PID: 10, Binary: "/bin/old"}}); err != nil {
			return err
		}
		_, err := r.Entries().Add(ctx, ledger.Entry{ID: "e-new", At: t0.Add(48 * time.Hour), Kind: ledger.KindExec, Severity: ledger.SeverityLow, Process: ledger.ProcessRef{ExecID: "p2", PID: 11, Binary: "/bin/new"}})
		return err
	}); err != nil {
		t.Fatalf("seed entries: %v", err)
	}
	arcPath := filepath.Join(dir, "archive.ndjson.gz")
	pr, err := store.PruneLedgerBefore(ctx, t0.Add(24*time.Hour), arcPath)
	if err != nil || pr.ArchivedCount != 1 || pr.DeletedCount != 1 {
		t.Fatalf("PruneLedgerBefore: %+v err=%v", pr, err)
	}
	f, err := os.Open(arcPath)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	raw, _ := io.ReadAll(gr)
	var rec map[string]any
	if err := json.Unmarshal(raw, &rec); err != nil || rec["id"] != "e-old" {
		t.Fatalf("unexpected archived record: %q err=%v", string(raw), err)
	}
}
