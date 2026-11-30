package sqlite_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestFleetPoliciesClusterScopedPKAndRetentionDensityCleanup(t *testing.T) {
	dir := t.TempDir()
	store, err := sqlite.Open(filepath.Join(dir, "ometsuke.db"), nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()
	ctx := t.Context()

	// Two clusters can maintain separate desired policies with the same name.
	if err := store.PutDesiredPolicy(ctx, domainfleet.DesiredPolicy{
		Name: "ometsuke-ssh", Cluster: "prod-eu", Mode: "enforce", YAML: "kind: TracingPolicy",
	}); err != nil {
		t.Fatalf("put prod-eu: %v", err)
	}
	if err := store.PutDesiredPolicy(ctx, domainfleet.DesiredPolicy{
		Name: "ometsuke-ssh", Cluster: "staging-us", Mode: "monitor", YAML: "kind: TracingPolicy",
	}); err != nil {
		t.Fatalf("put staging-us: %v", err)
	}
	all, err := store.ListDesiredPolicies(ctx, "")
	if err != nil {
		t.Fatalf("ListDesiredPolicies: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("desired policies len = %d, want 2: %+v", len(all), all)
	}

	// PruneLedgerBefore clears stale entry_density_30s counts (including straddling slot).
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	if err := store.Do(ctx, func(r port.Repos) error {
		e1 := ledger.Entry{ID: "old-1", At: t0.Add(5 * time.Second), Kind: ledger.KindExec, Severity: ledger.SeverityHigh, Process: ledger.ProcessRef{ExecID: "p1", PID: 10, Binary: "/bin/a"}}
		e2 := ledger.Entry{ID: "keep-1", At: t0.Add(20 * time.Second), Kind: ledger.KindExec, Severity: ledger.SeverityLow, Process: ledger.ProcessRef{ExecID: "p2", PID: 11, Binary: "/bin/b"}}
		if _, err := r.Entries().Add(ctx, e1); err != nil {
			return err
		}
		_, err := r.Entries().Add(ctx, e2)
		return err
	}); err != nil {
		t.Fatalf("seed entries: %v", err)
	}
	pr, err := store.PruneLedgerBefore(ctx, t0.Add(15*time.Second), "")
	if err != nil || pr.DeletedCount != 1 {
		t.Fatalf("PruneLedgerBefore = %+v, err=%v", pr, err)
	}
	var density ledger.Density
	if err := store.Read(ctx, func(r port.Repos) (err error) {
		density, err = r.Entries().Density(ctx, ledger.DensityWindow{From: t0, Until: t0.Add(time.Minute), Step: 30 * time.Second, Buckets: 2})
		return err
	}); err != nil {
		t.Fatalf("Density: %v", err)
	}
	if density.Total != 1 || len(density.Buckets) == 0 || density.Buckets[0].Low != 1 || density.Buckets[0].High != 0 {
		t.Fatalf("density after straddling prune = %+v, want Total=1 Low=1 High=0", density)
	}
}
