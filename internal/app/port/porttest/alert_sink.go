package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type AlertSink struct{ Err error }

func (s *AlertSink) Send(ctx context.Context, destination string, _ alert.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := alert.DestinationHost(destination); err != nil {
		return err
	}
	return s.Err
}

func RunAlertSinkContract(t *testing.T, s port.AlertSink, destination string) {
	t.Helper()
	n := alert.Notification{ID: "test-id", Kind: ledger.SignalTemporaryExec, ObservedAt: time.Unix(1, 0).UTC()}
	if err := s.Send(t.Context(), destination, n); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := s.Send(ctx, destination, n); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if err := s.Send(t.Context(), "http://external.test", n); err == nil {
		t.Fatal("accepted insecure external destination")
	}
}
