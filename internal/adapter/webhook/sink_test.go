package webhook_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/webhook"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestPayloadIsBoundedAndRedirectsStayLocal(t *testing.T) {
	var body map[string]any
	var key string
	redirect := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("followed redirect") }))
	defer redirect.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || json.Unmarshal(data, &body) != nil {
			t.Error("invalid JSON")
		}
		key = r.Header.Get("Idempotency-Key")
		http.Redirect(w, r, redirect.URL, http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	n := alert.Notification{ID: "opaque", Kind: ledger.SignalTemporaryTCP, ObservedAt: time.Unix(1, 0).UTC()}
	if err := webhook.New().Send(t.Context(), server.URL, n); err == nil {
		t.Fatal("redirect counted as success")
	}
	if len(body) != 4 || body["id"] != "opaque" || body["kind"] != "temporary-exec-tcp" || body["severity"] != "high" || body["observed_at"] != "1970-01-01T00:00:01Z" || key != "opaque" {
		t.Fatalf("wire: %v, key %s", body, key)
	}
}

func TestWebhookContract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer srv.Close()
	porttest.RunAlertSinkContract(t, webhook.New(), srv.URL)
}
