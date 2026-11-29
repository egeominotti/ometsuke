package alerts

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strconv"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type ChannelSettings struct {
	Channel                   alert.Channel
	Enabled, Configured       bool
	DestinationHost, Revision string
}

// ChannelUpdate retains each destination field the caller omits.
type ChannelUpdate struct {
	Enabled, Remove                                                                    bool
	ExpectedRevision                                                                   *string
	WebhookURL, SMTPHost, SMTPMode, SMTPUser, SMTPPassword, From, To, BotToken, ChatID *string
	SMTPPort                                                                           *int
	SlackWebhookURL, PagerDutyRoutingKey, PagerDutyEndpoint                            *string
	SyslogHost                                                                         *string
	SyslogPort                                                                         *int
	SyslogTLS                                                                          *bool
	OTLPEndpoint, OTLPBearerToken                                                      *string
}

type channelConfig struct {
	enabled  bool
	revision string
	dest     alert.Destination
}

func (c channelConfig) public() ChannelSettings {
	configured := c.dest != (alert.Destination{Channel: c.dest.Channel})
	settings := ChannelSettings{Channel: c.dest.Channel, Enabled: c.enabled, Configured: configured, Revision: c.revision}
	if configured {
		settings.DestinationHost = c.dest.DisplayHost()
	}
	return settings
}

func channelEnabledKey(c alert.Channel) string {
	if c == alert.Webhook {
		return enabledKey
	}
	return "alerts." + string(c) + ".enabled"
}

func channelRevisionKey(c alert.Channel) string {
	if c == alert.Webhook {
		return revisionKey
	}
	return "alerts." + string(c) + ".revision"
}

func readChannel(ctx context.Context, r port.Repos, c alert.Channel) (channelConfig, error) {
	cfg := channelConfig{dest: alert.Destination{Channel: c}}
	enabled, err := setting(ctx, r, channelEnabledKey(c))
	if err != nil {
		return cfg, err
	}
	cfg.enabled = enabled == "true"
	cfg.revision, err = setting(ctx, r, channelRevisionKey(c))
	if err != nil {
		return cfg, err
	}
	if cfg.revision == "" {
		cfg.revision = firstRevision
	}
	if c == alert.Webhook {
		cfg.dest.WebhookURL, err = setting(ctx, r, webhookKey)
		return cfg, err
	}
	raw, err := setting(ctx, r, "alerts."+string(c)+".destination")
	if err == nil && raw != "" {
		err = json.Unmarshal([]byte(raw), &cfg.dest)
	}
	return cfg, err
}

func listChannels(ctx context.Context, r port.Repos) ([]ChannelSettings, error) {
	out := make([]ChannelSettings, 0, len(alert.Channels()))
	for _, c := range alert.Channels() {
		cfg, err := readChannel(ctx, r, c)
		if err != nil {
			return nil, err
		}
		out = append(out, cfg.public())
	}
	return out, nil
}

func (s *Service) Channels(ctx context.Context) ([]ChannelSettings, error) {
	var out []ChannelSettings
	err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		out, err = listChannels(ctx, r)
		return err
	})
	return out, err
}

func (s *Service) ConfigureChannel(ctx context.Context, c alert.Channel, update ChannelUpdate) (ChannelSettings, error) {
	lock := s.locks[c]
	if lock == nil {
		return ChannelSettings{}, errs.Invalid("Unknown alert channel", "Choose webhook, email, Telegram, Slack, PagerDuty, Syslog or OTLP.")
	}
	if err := lock.Acquire(ctx); err != nil {
		return ChannelSettings{}, err
	}
	defer lock.Release()
	var out ChannelSettings
	var enabledChanged bool
	err := s.store.Do(ctx, func(r port.Repos) error {
		old, err := readChannel(ctx, r, c)
		if err != nil {
			return err
		}
		if update.ExpectedRevision != nil && *update.ExpectedRevision != old.revision {
			return errs.Conflict("Alert settings have changed", "Review the current destination and delivery setting before saving again.")
		}
		dest, err := update.apply(old.dest)
		if err != nil {
			return err
		}
		cfg := channelConfig{enabled: update.Enabled, revision: old.revision, dest: dest}
		out = cfg.public()
		enabledChanged = cfg.enabled != old.enabled
		if cfg == old {
			return nil
		}
		if old.enabled && (!cfg.enabled || old.dest != cfg.dest) {
			if c == alert.Webhook {
				err = r.Alerts().DisablePending(ctx)
			} else {
				err = r.Alerts().DisableChannel(ctx, c)
			}
			if err != nil {
				return err
			}
		}
		key, value := webhookKey, dest.WebhookURL
		if c != alert.Webhook {
			key = "alerts." + string(c) + ".destination"
			value = ""
			if out.Configured {
				b, err := json.Marshal(dest)
				if err != nil {
					return err
				}
				value = string(b)
			}
		}
		if err := r.Settings().Put(ctx, key, value); err != nil {
			return err
		}
		if err := r.Settings().Put(ctx, channelEnabledKey(c), strconv.FormatBool(cfg.enabled)); err != nil {
			return err
		}
		out.Revision = rand.Text()
		if err := r.Settings().Put(ctx, channelRevisionKey(c), out.Revision); err != nil {
			return err
		}
		_, err = r.Audit().Append(ctx, audit.AlertSettingsChange(s.now().UTC(), domainauth.OperatorName(ctx, s.operator), c.Label(), cfg.enabled))
		return err
	})
	if err == nil && enabledChanged {
		close(lock.changed)
		lock.changed = make(chan struct{})
	}
	return out, err
}
