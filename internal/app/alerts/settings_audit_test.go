package alerts

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

func TestWebhookEditsAreAuditedWithoutDestinationOrCredentials(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	service := New(store, &porttest.AlertSink{}, "Test operator", slog.Default())
	destination := "https://private.example/secret-route"
	if _, err := service.Configure(ctx, true, &destination, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Configure(ctx, true, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Configure(ctx, false, nil, nil); err != nil {
		t.Fatal(err)
	}
	err := store.Read(ctx, func(r port.Repos) error {
		records, err := r.Audit().Newest(ctx, 10)
		if err != nil {
			return err
		}
		if len(records) != 2 {
			t.Fatalf("two settings changes should have two audit records, got %d", len(records))
		}
		for _, entry := range records {
			if entry.Actor.Kind != audit.KindOperator || string(entry.Action) != "alert-settings" ||
				strings.Contains(entry.Subject+entry.Reason+entry.Detail, "private") ||
				strings.Contains(entry.Subject+entry.Reason+entry.Detail, "secret") {
				t.Fatal("settings audit failed attribution or disclosed the receiver")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
