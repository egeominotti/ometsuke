package alerts

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type testSender struct {
	fail alert.Channel
	sent []alert.Destination
}

func (s *testSender) Send(ctx context.Context, dest alert.Destination, _ alert.Notification, beforeHandoff func(context.Context) error) error {
	s.sent = append(s.sent, dest)
	if dest.Channel == s.fail {
		return errors.New("offline")
	}
	if dest.Channel == alert.Email {
		return beforeHandoff(ctx)
	}
	return nil
}

func TestChannelReceiptsSurviveRestartAndRotation(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	now := time.Now()
	sender := &testSender{fail: alert.Telegram}
	start := func() *Service {
		s := New(store, &porttest.AlertSink{}, "operator", slog.Default())
		s.now = func() time.Time { return now }
		s.SetChannelSender(sender)
		return s
	}
	s := start()
	cfg := ChannelUpdate{Enabled: true, SMTPHost: new("relay.example.test"), SMTPPort: new(465), SMTPMode: new("tls"), From: new("sender@example.test"), To: new("operator@example.test"), SMTPUser: new("smtp-user"), SMTPPassword: new("secret")}
	email, err := s.ConfigureChannel(ctx, alert.Email, cfg)
	if err != nil || !email.Enabled || !email.Configured {
		t.Fatalf("configure email: %+v, %v", email, err)
	}
	observe := func(exec ledger.ExecID) {
		t.Helper()
		e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: exec, Binary: "/tmp/synthetic", At: now})
		if err := store.Do(ctx, func(r port.Repos) error { return Observe(ctx, r, []ledger.Entry{e}, now) }); err != nil {
			t.Fatal(err)
		}
	}
	observe("first")
	tg, err := s.ConfigureChannel(ctx, alert.Telegram, ChannelUpdate{Enabled: true, BotToken: new("123456789:ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghi"), ChatID: new("-1001234567890")})
	if err != nil {
		t.Fatal(err)
	}
	observe("first")
	observe("second")
	send := func(c alert.Channel, want bool) {
		t.Helper()
		did, err := s.deliverChannel(ctx, c)
		if err != nil || did != want {
			t.Fatalf("%s delivery attempted=%v, want %v: %v", c, did, want, err)
		}
	}
	send(alert.Email, true)
	send(alert.Email, true)
	send(alert.Telegram, true)
	send(alert.Telegram, false)
	s = start()
	now = now.Add(time.Minute)
	sender.fail = ""
	send(alert.Email, false)
	send(alert.Telegram, true)
	send(alert.Telegram, false)
	overview, err := s.Overview(ctx)
	if err != nil || len(overview.Alerts) != 2 || len(overview.Channels) != 7 {
		t.Fatalf("overview: %+v, %v", overview, err)
	}
	for _, a := range overview.Alerts {
		if a.State != alert.Disabled {
			t.Fatal("legacy webhook receipt changed")
		}
		for _, d := range a.Deliveries {
			if d.Channel == alert.Email && (d.State != alert.Delivered || d.Attempts != 1) {
				t.Fatalf("email receipt %+v", d)
			}
		}
	}
	if len(sender.sent) != 4 {
		t.Fatal("unexpected duplicate notifications")
	}
	observe("third")
	rotated, err := s.ConfigureChannel(ctx, alert.Email, ChannelUpdate{Enabled: true, To: new("other@example.test"), ExpectedRevision: &email.Revision})
	if err != nil || rotated.Revision == email.Revision {
		t.Fatalf("partial edit: %+v, %v", rotated, err)
	}
	send(alert.Email, false)
	send(alert.Telegram, true)
	if _, err := s.ConfigureChannel(ctx, alert.Email, ChannelUpdate{Remove: true, ExpectedRevision: &email.Revision}); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("stale removal: %v", err)
	}
	if _, err := s.ConfigureChannel(ctx, alert.Telegram, ChannelUpdate{Enabled: false, ExpectedRevision: &tg.Revision}); err != nil {
		t.Fatal(err)
	}
	observe("fourth")
	send(alert.Email, true)
	if d := sender.sent[len(sender.sent)-1]; d.To != "other@example.test" || d.SMTPPassword != "secret" {
		t.Fatal("partial edit lost saved credentials or used stale recipient")
	}
	send(alert.Telegram, false)
	removed, err := s.ConfigureChannel(ctx, alert.Email, ChannelUpdate{Remove: true, ExpectedRevision: &rotated.Revision})
	if err != nil || removed.Configured || removed.DestinationHost != "" {
		t.Fatalf("remove: %+v, %v", removed, err)
	}
	if _, err := s.ConfigureChannel(ctx, alert.Email, ChannelUpdate{Enabled: true}); err == nil {
		t.Fatal("removed destination reused")
	}
}

func TestEnterpriseChannelsConfigureDeliverAndRemove(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	now := time.Now()
	sender := &testSender{}
	s := New(store, &porttest.AlertSink{}, "operator", slog.Default())
	s.now = func() time.Time { return now }
	s.SetChannelSender(sender)

	if _, err := s.ConfigureChannel(ctx, alert.Slack, ChannelUpdate{Enabled: true, SlackWebhookURL: new("https://hooks.slack.com/services/T/B/X")}); err != nil {
		t.Fatalf("configure slack: %v", err)
	}
	if _, err := s.ConfigureChannel(ctx, alert.PagerDuty, ChannelUpdate{Enabled: true, PagerDutyRoutingKey: new("0123456789abcdef0123456789abcdef")}); err != nil {
		t.Fatalf("configure pagerduty: %v", err)
	}
	if _, err := s.ConfigureChannel(ctx, alert.Syslog, ChannelUpdate{Enabled: true, SyslogHost: new("syslog.example.test"), SyslogPort: new(6514), SyslogTLS: new(true)}); err != nil {
		t.Fatalf("configure syslog: %v", err)
	}
	otlp, err := s.ConfigureChannel(ctx, alert.OTLP, ChannelUpdate{Enabled: true, OTLPEndpoint: new("https://otlp.example.test/v1/logs"), OTLPBearerToken: new("tok-1")})
	if err != nil {
		t.Fatalf("configure otlp: %v", err)
	}
	// Rotating OTLP endpoint without re-entering bearer token is refused.
	if _, err := s.ConfigureChannel(ctx, alert.OTLP, ChannelUpdate{Enabled: true, OTLPEndpoint: new("https://other.example.test/v1/logs"), ExpectedRevision: &otlp.Revision}); err == nil {
		t.Fatal("expected OTLP endpoint rotation without token to fail")
	}
	// Cross-channel fields are refused.
	if _, err := s.ConfigureChannel(ctx, alert.Slack, ChannelUpdate{Enabled: false, SyslogHost: new("syslog.example.test")}); err == nil {
		t.Fatal("expected cross-channel fields to fail")
	}

	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "ent-1", Binary: "/tmp/ent", At: now})
	if err := store.Do(ctx, func(r port.Repos) error { return Observe(ctx, r, []ledger.Entry{e}, now) }); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []alert.Channel{alert.Slack, alert.PagerDuty, alert.Syslog, alert.OTLP} {
		did, err := s.deliverChannel(ctx, ch)
		if err != nil || !did {
			t.Fatalf("deliver %s: did=%v err=%v", ch, did, err)
		}
	}
	if len(sender.sent) != 4 {
		t.Fatalf("sent = %d, want 4", len(sender.sent))
	}
}
