package e2e

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"
)

type wireChannel struct {
	Channel, Revision   string
	Host                string `json:"destination_host"`
	Enabled, Configured bool
}

func readDeliveryChannels(t *testing.T, p *proc, secrets []string) map[string]wireChannel {
	t.Helper()
	var overview struct {
		Channels []wireChannel
		Settings struct {
			Revision string
			Host     string `json:"destination_host"`
			Enabled  bool
		}
		Alerts []struct {
			Deliveries []struct {
				Channel, State string
				Attempts       int
			}
		}
	}
	body := settingsBody(t, p, alertsPath, secrets)
	if err := json.Unmarshal([]byte(body), &overview); err != nil {
		t.Fatal(err)
	}
	channels := make(map[string]wireChannel)
	for _, c := range overview.Channels {
		channels[c.Channel] = c
	}
	for _, c := range []string{"webhook", "email", "telegram", "slack", "pagerduty", "syslog", "otlp"} {
		if channels[c].Revision == "" {
			t.Fatalf("missing %s settings or revision", c)
		}
	}
	webhook := channels["webhook"]
	if len(overview.Channels) != 7 || overview.Settings.Revision != webhook.Revision || overview.Settings.Enabled != webhook.Enabled || overview.Settings.Host != webhook.Host {
		t.Fatal("legacy settings disagree with the webhook channel")
	}
	if len(overview.Alerts) != 1 || len(overview.Alerts[0].Deliveries) != 7 {
		t.Fatal("expected seven receipts on the historical local-only alert")
	}
	seen := map[string]bool{}
	for _, r := range overview.Alerts[0].Deliveries {
		if channels[r.Channel].Revision == "" || seen[r.Channel] || r.State != "disabled" || r.Attempts != 0 {
			t.Fatal("enabling a channel changed its historical receipt")
		}
		seen[r.Channel] = true
	}
	return channels
}

func TestBinaryAlertChannelsGuardPersistAndRedactConfiguration(t *testing.T) {
	localDecisionEnv(t)
	// Even a regression that schedules an old Telegram alert cannot leave the lab.
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	const password = "private-smtp-passphrase"
	const bot = "123456:synthetic-private-bot"
	secrets := []string{password, bot, "-100987654321", "private-smtp-user", "from-private@example.test", "to-private@example.test", "hidden-hook-path"}
	data := t.TempDir()
	p := replayAlert(t, data, secrets, "2026-01-02T12:00:00Z", "/tmp/synthetic-alert")
	waitWireAlert(t, p, "disabled")
	before := readDeliveryChannels(t, p, secrets)
	for _, c := range before {
		if c.Configured || c.Enabled || c.Host != "" {
			t.Fatal("fresh installation has an active or configured receiver")
		}
	}
	update := func(channel string, body map[string]any, operator bool, want int) wireChannel {
		t.Helper()
		status, text := putJSON(t, p, alertsPath+"/channels/"+channel, body, operator)
		assertNoCredentialValues(t, text, secrets)
		if status != want {
			t.Fatalf("update %s returned HTTP %d, want %d", channel, status, want)
		}
		var out wireChannel
		if want == http.StatusOK {
			if err := json.Unmarshal([]byte(text), &out); err != nil || out.Channel != channel || out.Revision == "" {
				t.Fatalf("missing public %s settings", channel)
			}
		}
		return out
	}
	email := map[string]any{
		"enabled": true, "expected_revision": before["email"].Revision,
		"smtp_host": "127.0.0.1", "smtp_port": 465, "smtp_mode": "tls", "smtp_user": secrets[3], "smtp_password": password, "from": secrets[4], "to": secrets[5],
	}
	update("email", email, false, http.StatusForbidden)
	update("unknown", map[string]any{"enabled": false}, true, http.StatusBadRequest)
	update("email", map[string]any{"enabled": false, "bot_token": bot}, true, http.StatusBadRequest)
	update("telegram", map[string]any{"enabled": true, "bot_token": bot, "chat_id": nil}, true, http.StatusBadRequest)
	saved := maps.Clone(before)
	saved["email"] = update("email", email, true, http.StatusOK)
	if !saved["email"].Enabled || !saved["email"].Configured || saved["email"].Host != "127.0.0.1" || saved["email"].Revision == before["email"].Revision {
		t.Fatal("SMTP configuration did not advance its public state")
	}
	update("email", map[string]any{"expected_revision": before["email"].Revision, "enabled": false}, true, http.StatusConflict)
	// A write-only password is scoped to the host and port to which it was supplied.
	for _, change := range []map[string]any{{"enabled": true, "smtp_host": "127.0.0.2"}, {"enabled": true, "smtp_port": 587}} {
		update("email", change, true, http.StatusBadRequest)
	}
	saved["telegram"] = update("telegram", map[string]any{"enabled": true, "bot_token": bot, "chat_id": secrets[2], "expected_revision": before["telegram"].Revision}, true, http.StatusOK)
	if !saved["telegram"].Configured || !saved["telegram"].Enabled || saved["telegram"].Host != "api.telegram.org" {
		t.Fatal("missing public Telegram state")
	}
	saved["webhook"] = update("webhook", map[string]any{"enabled": false, "webhook_url": "http://127.0.0.1:1/" + secrets[6]}, true, http.StatusOK)
	saved["slack"] = update("slack", map[string]any{"enabled": false, "slack_webhook_url": "https://hooks.slack.com/services/T/B/" + secrets[6], "expected_revision": before["slack"].Revision}, true, http.StatusOK)
	if !saved["slack"].Configured || saved["slack"].Host != "hooks.slack.com" {
		t.Fatal("missing public Slack state")
	}
	saved["pagerduty"] = update("pagerduty", map[string]any{"enabled": false, "pagerduty_routing_key": "0123456789abcdef" + secrets[6], "expected_revision": before["pagerduty"].Revision}, true, http.StatusOK)
	if !saved["pagerduty"].Configured || saved["pagerduty"].Host != "events.pagerduty.com" {
		t.Fatal("missing public PagerDuty state")
	}
	saved["syslog"] = update("syslog", map[string]any{"enabled": false, "syslog_host": "127.0.0.1", "syslog_port": 6514, "syslog_tls": true, "expected_revision": before["syslog"].Revision}, true, http.StatusOK)
	if !saved["syslog"].Configured || saved["syslog"].Host != "127.0.0.1" {
		t.Fatal("missing public Syslog state")
	}
	saved["otlp"] = update("otlp", map[string]any{"enabled": false, "otlp_endpoint": "https://otlp.example.test/v1/logs", "otlp_bearer_token": password, "expected_revision": before["otlp"].Revision}, true, http.StatusOK)
	if !saved["otlp"].Configured || saved["otlp"].Host != "otlp.example.test" {
		t.Fatal("missing public OTLP state")
	}
	if got := readDeliveryChannels(t, p, secrets); !maps.Equal(got, saved) {
		t.Fatal("a channel edit changed an independent configuration")
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	p = replayAlert(t, data, secrets, "2026-01-02T12:00:01Z", "/usr/bin/true")
	if got := readDeliveryChannels(t, p, secrets); !maps.Equal(got, saved) {
		t.Fatal("channel configuration or revision changed on restart")
	}
	if noop := update("email", map[string]any{"enabled": true, "expected_revision": saved["email"].Revision}, true, http.StatusOK); noop != saved["email"] {
		t.Fatal("retaining a destination changed its revision")
	}
	saved["email"] = update("email", map[string]any{"enabled": false, "smtp_port": 587, "smtp_password": password, "expected_revision": saved["email"].Revision}, true, http.StatusOK)
	if saved["email"].Enabled || !saved["email"].Configured {
		t.Fatal("authenticated SMTP rotation failed")
	}
	removed := update("telegram", map[string]any{"enabled": false, "remove": true, "expected_revision": saved["telegram"].Revision}, true, http.StatusOK)
	if removed.Enabled || removed.Configured || removed.Host != "" {
		t.Fatal("removed Telegram destination still appears configured")
	}
	update("telegram", map[string]any{"enabled": true, "expected_revision": removed.Revision}, true, http.StatusBadRequest)
	saved["telegram"] = removed
	if got := readDeliveryChannels(t, p, secrets); !maps.Equal(got, saved) {
		t.Fatal("partial update or removal affected another destination")
	}
	audit := settingsBody(t, p, "/api/v1/audit/export", secrets)
	if !strings.Contains(audit, "alert-settings") {
		t.Fatal("channel edits missing from audit")
	}
}
