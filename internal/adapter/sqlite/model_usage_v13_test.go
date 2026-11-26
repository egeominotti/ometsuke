package sqlite

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

// Each layout was deployed with version 13. These fixtures are independent
// of the current migration and contain synthetic provider totals only.
func TestModelUsageV13UpgradesEveryDeployedLayoutInPlace(t *testing.T) {
	for _, layout := range []string{"original", "cost", "durable"} {
		t.Run(layout, func(t *testing.T) {
			ctx := t.Context()
			path := filepath.Join(t.TempDir(), "previous.db")
			db, err := sql.Open("sqlite", dsn(path, writerPragmas))
			if err != nil {
				t.Fatal(err)
			}
			all, err := loadMigrations(migrationFiles)
			if err != nil {
				t.Fatal(err)
			}
			if err := migrate(ctx, db, all[:12]); err != nil {
				t.Fatal(err)
			}
			columns := "id,started_at,duration_ms,http_attempts,protocol,model,operation,outcome,input_tokens,input_source,output_tokens,output_source,estimated_cost_micros"
			extra, values := "", ""
			if layout != "original" {
				extra, columns, values = ",cost_complete INTEGER NOT NULL", columns+",cost_complete", ",1"
			}
			if layout == "durable" {
				extra += ",call_key TEXT NOT NULL UNIQUE,duration_known INTEGER NOT NULL"
				columns, values = columns+",call_key,duration_known", values+",'existing-call',1"
			}
			_, err = db.Exec(`CREATE TABLE model_calls (id INTEGER PRIMARY KEY,started_at INTEGER NOT NULL,duration_ms INTEGER NOT NULL,http_attempts INTEGER NOT NULL,
				protocol TEXT NOT NULL,model TEXT NOT NULL,operation TEXT NOT NULL,outcome TEXT NOT NULL,input_tokens INTEGER NOT NULL,input_source TEXT NOT NULL,
				output_tokens INTEGER NOT NULL,output_source TEXT NOT NULL,estimated_cost_micros INTEGER NOT NULL` + extra + `);
				CREATE INDEX model_calls_time ON model_calls(started_at,id);
				INSERT INTO schema_migrations VALUES(13);
				INSERT INTO model_calls(` + columns + `) VALUES(8,10,0,1,'openai-chat','sample','section-question','success',17,'reported',7,'estimated',5` + values + `)`)
			if err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			store, err := Open(path, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.Do(ctx, func(r port.Repos) error {
				start := time.Unix(0, 0)
				usage, err := r.Budget().Calls(ctx, start, start.Add(time.Minute), budget.CallKey{})
				if err != nil {
					return err
				}
				if len(usage.Recent) != 1 {
					t.Fatalf("historical calls: %d", len(usage.Recent))
				}
				row := usage.Recent[0]
				if row.ID == "" || layout == "durable" && row.ID != "existing-call" || !row.DurationKnown || !row.CostComplete ||
					row.Input != (budget.TokenCount{Value: 17, Source: "reported"}) || row.Output != (budget.TokenCount{Value: 7, Source: "estimated"}) ||
					row.EstimatedCostMicros != 5 || row.HTTPAttempts != 1 || row.DurationMS != 0 || row.Outcome != "success" {
					t.Fatalf("historical measurements changed: %+v", row)
				}
				if err := r.Budget().RecordCall(ctx, row); err != nil {
					return err
				}
				row.ID = "new-call"
				return r.Budget().RecordCall(ctx, row)
			}); err != nil {
				t.Fatal(err)
			}
			var rows, version int
			if err := store.db.QueryRow("SELECT count(*),(SELECT max(version) FROM schema_migrations) FROM model_calls").Scan(&rows, &version); err != nil || rows != 2 || version < 14 {
				t.Fatalf("post-upgrade upsert or version: %d rows, v%d, %v", rows, version, err)
			}
		})
	}
}
