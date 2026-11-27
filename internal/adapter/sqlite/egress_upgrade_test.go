package sqlite

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

func TestEgressReviewUpgradeIndexesExistingBindingsAndAlertActivity(t *testing.T) {
	ctx := t.Context()
	ms, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", dsn(filepath.Join(t.TempDir(), "work.db"), writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrate(ctx, db, ms[:16]); err != nil {
		t.Fatal(err)
	}
	moments := []string{"2025-04-21T12:33:55Z", "2025-04-21T12:33:55.1Z", "2025-04-21T12:33:55.012345678+02:30"}
	for i, v := range moments {
		at, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			t.Fatal(err)
		}
		buf, err := json.Marshal(alert.EgressEvidence{Last: at})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO alerts(id,kind,observed_at,evidence,state,egress) VALUES(?,'workload-egress-outside',1,'[]','disabled',?)", strconv.Itoa(i), string(buf)); err != nil {
			t.Fatal(err)
		}
	}
	for _, gen := range []string{"first", "second"} {
		target := egress.Target{Key: "docker:box", Kind: "docker", Name: "box", Generation: gen}
		buf, _ := json.Marshal(target)
		p, _ := json.Marshal(egress.Profile{Target: target, Rules: []egress.Rule{{Address: "192.0.2.9", Port: 443}}})
		if _, err := db.ExecContext(ctx, "INSERT INTO egress_profiles(key,generation,target,profile,watched) VALUES(?,?,?,?,0)", target.Key, gen, string(buf), string(p)); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrate(ctx, db, ms); err != nil {
		t.Fatal(err)
	}
	for i, v := range moments {
		want, _ := time.Parse(time.RFC3339Nano, v)
		var got int64
		if err := db.QueryRowContext(ctx, "SELECT egress_last FROM alerts WHERE id=?", strconv.Itoa(i)).Scan(&got); err != nil || got != want.UnixNano() {
			t.Fatalf("%s: %d %v", v, got, err)
		}
	}
	repo := egressRepo{db}
	items, err := repo.Targets(ctx, 1)
	if err != nil || len(items) != 1 || items[0].Generation != "second" {
		t.Fatalf("latest %v %v", items, err)
	}
	p, err := repo.Profile(ctx, egress.Target{Key: "docker:box", Generation: "first"})
	if err != nil || p.Target.Generation != "first" {
		t.Fatal(p, err)
	}
	r, err := repo.PriorDraft(ctx, egress.Target{Key: "docker:new", Kind: "docker", Name: "box"})
	if err != nil || len(r) != 1 || r[0].Port != 443 {
		t.Fatal(r, err)
	}
}
