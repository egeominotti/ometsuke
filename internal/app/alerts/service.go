// Package alerts records anomaly detections and delivers their notifications.
package alerts

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type Settings struct {
	Revision        string
	Enabled         bool
	DestinationHost string
}
type Overview struct {
	Settings Settings
	Alerts   []alert.Record
}

type Service struct {
	store    port.UnitOfWork
	operator string
	sink     port.AlertSink
	log      *slog.Logger
	now      func() time.Time
	// Serialize a destination change with any in-flight outbound request;
	// after Configure returns the previous destination receives no more sends.
	delivery sync.Mutex
}

func New(store port.UnitOfWork, sink port.AlertSink, operator string, log *slog.Logger) *Service {
	return &Service{store: store, operator: operator, sink: sink, log: log, now: time.Now}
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
func config(ctx context.Context, r port.Repos) (Settings, string, error) {
	enabled, err := setting(ctx, r, enabledKey)
	if err != nil {
		return Settings{}, "", err
	}
	revision, err := setting(ctx, r, revisionKey)
	if err != nil {
		return Settings{}, "", err
	}
	if revision == "" {
		revision = firstRevision
	}
	url, err := setting(ctx, r, webhookKey)
	out := Settings{Enabled: enabled == "true", Revision: revision}
	if err == nil && url != "" {
		out.DestinationHost, err = alert.DestinationHost(url)
	}
	return out, url, err
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	var out Overview
	err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		out.Settings, _, err = config(ctx, r)
		if err != nil {
			return err
		}
		out.Alerts, err = r.Alerts().Newest(ctx, 100)
		return err
	})
	return out, err
}

func (s *Service) Configure(ctx context.Context, enabled bool, url, expectedRevision *string) (Settings, error) {
	s.delivery.Lock()
	defer s.delivery.Unlock()
	var out Settings
	err := s.store.Do(ctx, func(r port.Repos) error {
		old, oldURL, err := config(ctx, r)
		if err != nil {
			return err
		}
		if expectedRevision != nil && *expectedRevision != old.Revision {
			return errs.Conflict("Webhook settings have changed", "Review the current destination and delivery setting before saving again.")
		}
		destination := oldURL
		if url != nil {
			destination = *url
		}
		out = Settings{Enabled: enabled, Revision: old.Revision}
		if destination != "" || enabled {
			out.DestinationHost, err = alert.DestinationHost(destination)
			if err != nil {
				return err
			}
		}
		if destination == oldURL && old.Enabled == enabled {
			return nil
		}
		if old.Enabled && (!enabled || destination != oldURL) {
			if err := r.Alerts().DisablePending(ctx); err != nil {
				return err
			}
		}
		if err := r.Settings().Put(ctx, webhookKey, destination); err != nil {
			return err
		}
		if err := r.Settings().Put(ctx, enabledKey, strconv.FormatBool(enabled)); err != nil {
			return err
		}
		out.Revision = rand.Text()
		if err := r.Settings().Put(ctx, revisionKey, out.Revision); err != nil {
			return err
		}
		_, err = r.Audit().Append(ctx, audit.AlertSettingsChange(s.now().UTC(), s.operator, enabled))
		return err
	})
	return out, err
}
