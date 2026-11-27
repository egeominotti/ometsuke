package alertdelivery

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

var notification = alert.Notification{ID: "opaque-123", Kind: ledger.SignalTemporaryTCP, ObservedAt: time.Unix(1, 0).UTC()}
var telegramDest = alert.Destination{Channel: alert.Telegram, ChatID: "-100123456789", BotToken: "123456:test_bot-token"}

func TestTelegramPostsOnlyNotificationMetadata(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		var params map[string]any
		if err != nil || json.Unmarshal(body, &params) != nil || len(params) != 2 || r.Method != http.MethodPost || r.URL.Path != "/bot123456:test_bot-token/sendMessage" || r.URL.RawQuery != "" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected Bot API request")
		}
		if params["chat_id"] != float64(-100123456789) || params["text"] != "Ometsuke alert\nID: opaque-123\nKind: temporary-exec-tcp\nSeverity: high\nObserved at: 1970-01-01T00:00:01Z" {
			t.Error("wrong chat or message")
		}
		io.WriteString(w, `{"ok":true,"result":{"message_id":12}}`)
	}))
	defer srv.Close()
	s, err := NewWithTelegramLoopback(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Send(t.Context(), telegramDest, notification, nil); err != nil {
		t.Fatal(err)
	}
}

func TestTelegramRejectsFailuresWithoutExposingRecipientOrToken(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("followed redirect") }))
	defer target.Close()
	for name, response := range map[string]func(http.ResponseWriter, *http.Request){
		"HTTP error": func(w http.ResponseWriter, _ *http.Request) { http.Error(w, telegramDest.BotToken, 429) },
		"API refusal": func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, `{"ok":false,"description":"`+telegramDest.ChatID+`"}`)
		},
		"truncated acknowledgement": func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"ok":true`) },
		"redirect":                  func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 307) },
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(response))
			defer srv.Close()
			s, err := NewWithTelegramLoopback(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			err = s.Send(t.Context(), telegramDest, notification, nil)
			if err == nil || strings.Contains(err.Error(), telegramDest.BotToken) || strings.Contains(err.Error(), telegramDest.ChatID) {
				t.Fatalf("unsafe or missing error: %v", err)
			}
		})
	}
}

func TestTelegramLoopbackRequiresAnExplicitLocalOrigin(t *testing.T) {
	for _, raw := range []string{"", "http://localhost:8080", "https://127.0.0.1", "http://example.test", "http://127.0.0.1:0", "http://user@127.0.0.1", "http://127.0.0.1/bot", "http://127.0.0.1?key", "http://127.0.0.1#x", "http://[::1%25lo]:80"} {
		if _, err := NewWithTelegramLoopback(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestTelegramCancellationInterruptsTheRequest(t *testing.T) {
	received := make(chan struct{})
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		close(received)
		select {
		case <-done:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(done)
	s, err := NewWithTelegramLoopback(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- s.Send(ctx, telegramDest, notification, nil) }()
	select {
	case <-received:
	case err := <-result:
		t.Fatalf("no request: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("no request")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation did not interrupt request")
	}
}
