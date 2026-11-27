package port

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type AlertSink interface {
	Send(ctx context.Context, destination string, notification alert.Notification) error
}

// ErrEmailRejected identifies a definitive 4xx or 5xx reply to the DATA terminator.
var ErrEmailRejected = errors.New("SMTP server rejected the completed message")

// ChannelSender calls beforeEmailHandoff once, after writing email content and
// before sending SMTP's DATA terminator. A callback error aborts the connection.
// After the callback succeeds, only nil or ErrEmailRejected is a known outcome.
// Telegram does not call the callback.
type ChannelSender interface {
	Send(ctx context.Context, dest alert.Destination, n alert.Notification, beforeEmailHandoff func(context.Context) error) error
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

	// Email and Telegram deliveries are attached only on the first Add of an ID.
	DueChannel(context.Context, alert.Channel, time.Time) (alert.Delivery, error)
	EmailReceipt(context.Context, string) (alert.Receipt, error)
	HasUncertainEmail(context.Context) (bool, error)
	// UncertainEmails lists held notifications and their email receipts in
	// ascending alert ID order, starting strictly after the cursor.
	UncertainEmails(ctx context.Context, after string, limit int) ([]alert.Record, error)
	// UpdateReceipt replaces a receipt only if its state, attempt count and
	// handoff revision still match before. A stale write returns ErrConflict.
	UpdateReceipt(ctx context.Context, id string, before, after alert.Receipt) error
	DisableChannel(context.Context, alert.Channel) error
}
