package alertdelivery

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type roundTripFn func(*http.Request) (*http.Response, error)

func (f roundTripFn) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestEnterpriseAlertDeliveries(t *testing.T) {
	var seen []string
	sink := New()
	sink.client = &http.Client{Transport: roundTripFn(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, r.URL.String()+"|"+string(body))
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
			Header:     make(http.Header),
		}, nil
	})}

	notif := alert.Notification{
		ID:         strings.Repeat("a", 64),
		Kind:       ledger.SignalTemporaryTCP,
		ObservedAt: time.Date(2026, 11, 29, 4, 0, 0, 0, time.UTC),
	}

	if err := sink.Send(context.Background(), alert.Destination{
		Channel:         alert.Slack,
		SlackWebhookURL: "https://hooks.slack.com/services/T00/B00/XXX",
	}, notif, nil); err != nil {
		t.Fatalf("slack send: %v", err)
	}

	if err := sink.Send(context.Background(), alert.Destination{
		Channel:             alert.PagerDuty,
		PagerDutyRoutingKey: "0123456789abcdef0123456789abcdef",
	}, notif, nil); err != nil {
		t.Fatalf("pagerduty send: %v", err)
	}

	if err := sink.Send(context.Background(), alert.Destination{
		Channel:         alert.OTLP,
		OTLPEndpoint:    "https://otel.acme.io/v1/logs",
		OTLPBearerToken: "otel-secret",
	}, notif, nil); err != nil {
		t.Fatalf("otlp send: %v", err)
	}

	if len(seen) != 3 {
		t.Fatalf("expected 3 deliveries, got %d", len(seen))
	}
	if !strings.Contains(seen[0], "hooks.slack.com") || !strings.Contains(seen[1], "events.pagerduty.com") || !strings.Contains(seen[2], "resourceLogs") {
		t.Fatalf("unexpected delivery payloads: %v", seen)
	}

	line := formatSyslogRFC5424("worker-1", notif)
	if !strings.HasPrefix(line, "<8") || !strings.Contains(line, "ometsuke@0") {
		t.Fatalf("unexpected RFC 5424 line: %s", line)
	}
}
