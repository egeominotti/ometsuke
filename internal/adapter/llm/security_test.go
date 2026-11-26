package llm_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestCredentialStaysAtTheConfiguredOrigin(t *testing.T) {
	var received atomic.Int32
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { received.Add(1) }))
	defer elsewhere.Close()
	configured := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL, http.StatusTemporaryRedirect)
	}))
	defer configured.Close()
	client := llm.New(func() string { return "test-secret" }, configured.URL, "test", nil)
	_, _, err := client.Explain(t.Context(), port.Brief{})
	if err == nil || received.Load() != 0 || strings.Contains(err.Error(), "test-secret") {
		t.Fatal("redirect disclosed credentials or succeeded")
	}
}

func TestQuestionsAreRedactedAndRepliesAreAtomic(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil || strings.Contains(string(raw), "secret-value") {
			t.Error("question was not redacted")
		}
		modelResponse(w, "end_turn", `{"claims":[{"text":"First","refs":[1]},{"text":"Second","refs":[2]}]}`)
	}))
	defer server.Close()
	claims, u, err := llm.New(func() string { return "dummy" }, server.URL, "test", nil).Answer(t.Context(), port.Brief{Evidence: 1}, "What did --password=secret-value mean?")
	if err == nil || len(claims) != 0 || u.OutputTokens != 3 {
		t.Fatalf("claims=%v usage=%v err=%v", claims, u, err)
	}
}

func TestInvalidEndpointRefusedBeforeCalling(t *testing.T) {
	// A URL with userinfo is invalid even on this loopback server.
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("called invalid URL") }))
	defer server.Close()
	endpoint := strings.Replace(server.URL, "http://", "http://user:example@", 1)
	_, _, err := llm.New(func() string { return "dummy" }, endpoint, "model", nil).Explain(context.Background(), port.Brief{})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("unexpected error classification: %v", err)
	}
}
