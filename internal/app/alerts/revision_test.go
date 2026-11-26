package alerts

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestStaleEditCannotDisableOrReplaceAnotherOperatorsDestination(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	service := New(store, &porttest.AlertSink{}, "operator", slog.Default())
	view, err := service.Overview(ctx)
	if err != nil || view.Settings.Revision == "" {
		t.Fatalf("first revision unavailable: %v", err)
	}
	initial := view.Settings.Revision
	one, two := "https://example.test/one", "https://example.test/two"
	configured, err := service.Configure(ctx, true, &one, &initial)
	if err != nil || configured.Revision == initial || configured.Revision == "" {
		t.Fatalf("save new destination: %+v, %v", configured, err)
	}
	service = New(store, &porttest.AlertSink{}, "operator", slog.Default())
	kept, err := service.Configure(ctx, true, nil, &configured.Revision)
	if err != nil || kept.Revision != configured.Revision {
		t.Fatal("no-op or restart changed revision")
	}
	rotated, err := service.Configure(ctx, true, &two, &configured.Revision)
	if err != nil || rotated.Revision == configured.Revision || rotated.DestinationHost != configured.DestinationHost {
		t.Fatal("same-host path rotation did not advance revision")
	}
	if _, err := service.Configure(ctx, false, nil, &configured.Revision); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("stale disable: %v", err)
	}
	if _, err := service.Configure(ctx, true, &one, &configured.Revision); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("stale replacement: %v", err)
	}
	view, err = service.Overview(ctx)
	if err != nil || view.Settings != rotated {
		t.Fatalf("lost newer configuration: %+v, %v", view.Settings, err)
	}
	disabled, err := service.Configure(ctx, false, nil, nil)
	if err != nil || disabled.Enabled || disabled.Revision == rotated.Revision {
		t.Fatal("unconditional provisioning failed")
	}
	if _, err := service.Configure(ctx, false, nil, &rotated.Revision); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("stale no-op disable: %v", err)
	}
}
