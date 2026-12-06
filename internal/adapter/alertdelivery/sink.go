// Package alertdelivery sends the public notification projection over SMTP or Telegram.
package alertdelivery

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/serviceurl"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const deliveryTimeout = 5 * time.Second

type Sink struct {
	telegramOrigin string
	client         *http.Client
}

func New() *Sink {
	return &Sink{
		telegramOrigin: "https://" + alert.TelegramHost,
		client: &http.Client{
			Timeout:       deliveryTimeout,
			Transport:     serviceurl.NewTransport(),
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// NewWithTelegramLoopback routes the Bot API to an operator's local simulator.
func NewWithTelegramLoopback(raw string) (*Sink, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("invalid Telegram simulator origin")
	}
	_, err = alert.DestinationHost(raw)
	if err != nil || u.Scheme != "http" || !(u.EscapedPath() == "" || u.EscapedPath() == "/") || u.ForceQuery || u.RawQuery != "" {
		return nil, errors.New("Telegram simulator requires an HTTP origin on a literal loopback IP")
	}
	s := New()
	s.telegramOrigin = "http://" + u.Host
	return s, nil
}

var notificationID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func (s *Sink) Send(ctx context.Context, d alert.Destination, n alert.Notification, beforeEmailHandoff func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := d.Validate(); err != nil {
		return err
	}
	if !notificationID.MatchString(n.ID) || ledger.SignalTitle(n.Kind) == "" || n.ObservedAt.IsZero() {
		return errors.New("invalid alert notification")
	}
	switch d.Channel {
	case alert.Email:
		if beforeEmailHandoff == nil {
			return errors.New("email delivery requires a durable handoff")
		}
		return sendSMTP(ctx, d, n, nil, beforeEmailHandoff)
	case alert.Telegram:
		return s.sendTelegram(ctx, d, n)
	case alert.Slack:
		return s.sendSlack(ctx, d, n)
	case alert.PagerDuty:
		return s.sendPagerDuty(ctx, d, n)
	case alert.Syslog:
		return s.sendSyslog(ctx, d, n)
	case alert.OTLP:
		return s.sendOTLP(ctx, d, n)
	default:
		return errors.New("unsupported notification channel")
	}
}

func notificationText(n alert.Notification) string {
	return fmt.Sprintf("Ometsuke alert\nID: %s\nKind: %s\nSeverity: %s\nObserved at: %s",
		n.ID, n.Kind, ledger.SignalSeverity(n.Kind).String(), n.ObservedAt.UTC().Format(time.RFC3339Nano))
}
