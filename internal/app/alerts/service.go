// Package alerts records anomaly detections and delivers their notifications.
package alerts

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/coordination"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type Settings struct {
	Revision        string
	Enabled         bool
	DestinationHost string
}
type Overview struct {
	Settings          Settings
	Channels          []ChannelSettings
	Alerts            []alert.Record
	HasUncertainEmail bool
}

type Service struct {
	store    port.UnitOfWork
	operator string
	sink     port.AlertSink
	sender   port.ChannelSender
	log      *slog.Logger
	now      func() time.Time
	// Serialize a destination change with any in-flight outbound request;
	// after Configure returns the previous destination receives no more sends.
	locks map[alert.Channel]*deliveryLock
}

type deliveryLock struct {
	coordination.Gate
	// Closed after committing a change to the channel's enabled switch.
	changed chan struct{}
}

func New(store port.UnitOfWork, sink port.AlertSink, operator string, log *slog.Logger) *Service {
	locks := make(map[alert.Channel]*deliveryLock)
	for _, c := range alert.Channels() {
		locks[c] = &deliveryLock{Gate: coordination.NewGate(), changed: make(chan struct{})}
	}
	return &Service{store: store, operator: operator, sink: sink, log: log, now: time.Now, locks: locks}
}

const enabledKey = "alerts.enabled"
const webhookKey = "alerts.webhook"
const revisionKey = "alerts.revision"
const firstRevision = "initial"

func setting(ctx context.Context, r port.Repos, key string) (string, error) {
	v, err := r.Settings().Get(ctx, key)
	if errors.Is(err, errs.ErrNotFound) {
		return "", nil
	}
	return v, err
}

// SetChannelSender connects email and Telegram delivery before Run starts.
func (s *Service) SetChannelSender(sender port.ChannelSender) { s.sender = sender }

func legacy(c ChannelSettings) Settings {
	return Settings{Enabled: c.Enabled, DestinationHost: c.DestinationHost, Revision: c.Revision}
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	var out Overview
	err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		out.Channels, err = listChannels(ctx, r)
		if err != nil {
			return err
		}
		out.Settings = legacy(out.Channels[0])
		out.HasUncertainEmail, err = r.Alerts().HasUncertainEmail(ctx)
		if err != nil {
			return err
		}
		out.Alerts, err = r.Alerts().Newest(ctx, 100)
		return err
	})
	return out, err
}

// Configure preserves the original webhook settings API.
func (s *Service) Configure(ctx context.Context, enabled bool, url, expectedRevision *string) (Settings, error) {
	out, err := s.ConfigureChannel(ctx, alert.Webhook, ChannelUpdate{Enabled: enabled, WebhookURL: url, ExpectedRevision: expectedRevision})
	return legacy(out), err
}
