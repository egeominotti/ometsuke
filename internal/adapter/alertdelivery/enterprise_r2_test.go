package alertdelivery

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type errRoundTripper struct{ err error }

func (e errRoundTripper) RoundTrip(*http.Request) (*http.Response, error) { return nil, e.err }

func TestSlackShortIDNoPanicAndSecretRedaction(t *testing.T) {
	sink := New()
	sink.client = &http.Client{Transport: errRoundTripper{err: http.ErrHandlerTimeout}}
	const secretURL = "https://hooks.slack.com/services/T00000000/B00000000/SUPERSECRETTOKEN"
	err := sink.sendSlack(t.Context(), alert.Destination{
		Channel:         alert.Slack,
		SlackWebhookURL: secretURL,
	}, alert.Notification{
		ID:         "short",
		Kind:       ledger.SignalTemporaryTCP,
		ObservedAt: time.Now().UTC(),
	})
	if err == nil {
		t.Fatal("expected delivery error")
	}
	if strings.Contains(err.Error(), "SUPERSECRETTOKEN") || strings.Contains(err.Error(), "hooks.slack.com") {
		t.Fatalf("error leaked secret Slack webhook URL: %v", err)
	}
}
