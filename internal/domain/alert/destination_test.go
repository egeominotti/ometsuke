package alert_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestDestinationShowsOnlyTheHost(t *testing.T) {
	for _, tc := range []struct {
		d    alert.Destination
		host string
	}{
		{alert.Destination{Channel: alert.Webhook, WebhookURL: "https://example.test/private?key=secret"}, "example.test"},
		{alert.Destination{Channel: alert.Email, SMTPHost: "smtp.example.test", SMTPPort: 587, SMTPMode: "starttls", From: "from@example.test", To: "to+tag@example.test", SMTPUser: "private", SMTPPassword: "secret"}, "smtp.example.test"},
		{alert.Destination{Channel: alert.Email, SMTPHost: "::1", SMTPPort: 2525, SMTPMode: "loopback", From: "from@example.test", To: "to@example.test"}, "::1"},
		{alert.Destination{Channel: alert.Telegram, ChatID: "-1001234567890", BotToken: "123456:Abc_def-123"}, "api.telegram.org"},
		{alert.Destination{Channel: alert.Telegram, ChatID: "@ops_channel", BotToken: "123456:Abc_def-123"}, "api.telegram.org"},
	} {
		if err := tc.d.Validate(); err != nil || tc.d.DisplayHost() != tc.host {
			t.Errorf("channel %s: %v, host %q", tc.d.Channel, err, tc.d.DisplayHost())
		}
	}
}

func TestDestinationRefusesUnsafeConfiguration(t *testing.T) {
	email := alert.Destination{Channel: alert.Email, SMTPHost: "mail.example.test", SMTPPort: 465, SMTPMode: "tls", From: "from@example.test", To: "to@example.test"}
	for name, change := range map[string]func(*alert.Destination){
		"recipient header":    func(d *alert.Destination) { d.To += "\r\nBcc: private@example.test" },
		"multiple recipients": func(d *alert.Destination) { d.To += ",private@example.test" },
		"envelope syntax":     func(d *alert.Destination) { d.From = "Display <private@example.test>" },
		"host contains user":  func(d *alert.Destination) { d.SMTPHost = "private@relay.test" },
		"port too large":      func(d *alert.Destination) { d.SMTPPort = 65536 },
		"missing port":        func(d *alert.Destination) { d.SMTPPort = 0 },
		"unknown TLS mode":    func(d *alert.Destination) { d.SMTPMode = "plain" },
		"remote plaintext":    func(d *alert.Destination) { d.SMTPMode = "loopback" },
		"DNS plaintext":       func(d *alert.Destination) { d.SMTPMode = "loopback"; d.SMTPHost = "localhost" },
		"plaintext credentials": func(d *alert.Destination) {
			d.SMTPMode = "loopback"
			d.SMTPHost = "127.0.0.1"
			d.SMTPUser = "private"
			d.SMTPPassword = "secret"
		},
		"missing auth username":  func(d *alert.Destination) { d.SMTPPassword = "secret" },
		"missing auth password":  func(d *alert.Destination) { d.SMTPUser = "private" },
		"ambiguous auth payload": func(d *alert.Destination) { d.SMTPUser = "private\x00name"; d.SMTPPassword = "secret" },
		"bot token URL injection": func(d *alert.Destination) {
			*d = alert.Destination{Channel: alert.Telegram, BotToken: "123:secret/method?key=private", ChatID: "-123"}
		},
		"invalid chat": func(d *alert.Destination) {
			*d = alert.Destination{Channel: alert.Telegram, BotToken: "123:secret", ChatID: "private@example.test"}
		},
		"unknown channel": func(d *alert.Destination) { d.Channel = "private" },
	} {
		t.Run(name, func(t *testing.T) {
			d := email
			change(&d)
			err := d.Validate()
			if !errors.Is(err, errs.ErrInvalid) || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "secret") || d.DisplayHost() != "" {
				t.Fatalf("invalid configuration exposed a host or returned an unsafe error: %v", err)
			}
		})
	}
}
