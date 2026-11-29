package sqlite

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Upgrade a store with a failed webhook attempt still waiting for its retry.
// Neither newly available channel should receive the historical alert.
func TestUpgradeRetainsPendingWebhookAndItsDestination(t *testing.T) {
	ctx := t.Context()
	all, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	before, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	defer before.Close()
	if err := migrate(ctx, before, all[:17]); err != nil {
		t.Fatal(err)
	}
	if _, err = before.ExecContext(ctx, `
		INSERT INTO settings(key,value) VALUES ('alerts.enabled','true'),('alerts.webhook','https://example.test/private'),('alerts.revision','previous');
		INSERT INTO alerts (id,kind,observed_at,evidence,state,attempts,next_attempt)
		VALUES ('existing','temporary_exec',1,'[]','pending',1,100);`); err != nil {
		t.Fatal(err)
	}
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}
	after, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer after.Close()
	err = after.Read(ctx, func(r port.Repos) error {
		repo := r.Alerts()
		at := time.Unix(0, 100)
		d, err := repo.Due(ctx, at)
		if err != nil || d.ID != "existing" || d.Attempts != 1 || !d.NextAttempt.Equal(at) {
			t.Fatal("lost pending webhook retry", err)
		}
		rows, err := repo.Newest(ctx, 1)
		if err != nil || len(rows) != 1 || len(rows[0].Deliveries) != len(alert.Channels()) {
			t.Fatal("lost webhook history", err)
		}
		if d := rows[0].Deliveries[0]; d.Channel != alert.Webhook || d.Attempts != 1 || d.State != alert.Pending {
			t.Fatal("wrong webhook receipt")
		}
		allChannels := alert.Channels()
		for _, c := range allChannels[1:] {
			if _, err := repo.DueChannel(ctx, c, at); !errors.Is(err, errs.ErrNotFound) {
				t.Fatal("created historical delivery", c, err)
			}
		}
		for k, v := range map[string]string{"alerts.enabled": "true", "alerts.webhook": "https://example.test/private", "alerts.revision": "previous"} {
			if got, err := r.Settings().Get(ctx, k); err != nil || got != v {
				t.Error("lost legacy setting", k)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpgradePreservesExistingChannelReceipts(t *testing.T) {
	ctx := t.Context()
	all, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	before, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	defer before.Close()
	if err := migrate(ctx, before, all[:18]); err != nil {
		t.Fatal(err)
	}
	if _, err := before.ExecContext(ctx, `
		INSERT INTO alerts (id,kind,observed_at,evidence,state,attempts,next_attempt)
		VALUES ('existing','temporary-exec',1,'[]','disabled',0,0);
		INSERT INTO alert_deliveries (alert_id,channel,state,attempts,next_attempt)
		VALUES ('existing','email','pending',2,60),('existing','telegram','delivered',1,0);`); err != nil {
		t.Fatal(err)
	}
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Read(ctx, func(r port.Repos) error {
		rows, err := r.Alerts().Newest(ctx, 1)
		if err != nil || len(rows) != 1 || len(rows[0].Deliveries) != len(alert.Channels()) {
			t.Fatalf("lost legacy receipts: %+v, %v", rows, err)
		}
		email, telegram := rows[0].Deliveries[1], rows[0].Deliveries[2]
		if email.Channel != alert.Email || email.State != alert.Pending || email.Attempts != 2 || email.AttemptRevision != "" || email.NextAttempt.UnixNano() != 60 {
			t.Fatalf("changed legacy email: %+v", email)
		}
		if telegram.Channel != alert.Telegram || telegram.State != alert.Delivered || telegram.Attempts != 1 {
			t.Fatalf("changed legacy Telegram: %+v", telegram)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
