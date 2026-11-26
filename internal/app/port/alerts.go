package port

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type AlertSink interface {
	Send(ctx context.Context, destination string, notification alert.Notification) error
}

type AlertRepository interface {
	// Peer returns the newest qualifying opposite observation in event time
	// for the same host, execution identity and binary, or ErrNotFound.
	Peer(context.Context, ledger.Entry) (ledger.Entry, error)
	Add(context.Context, alert.Record) error // idempotent by signal evidence
	Newest(context.Context, int) ([]alert.Record, error)
	Due(context.Context, time.Time) (alert.Record, error)
	Settle(context.Context, alert.Record) error
	DisablePending(context.Context) error
}
