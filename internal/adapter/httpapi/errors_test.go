package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// debugLog returns a logger that keeps every record, debug included.
func debugLog() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})), &buf
}

func TestCanceledRequestIsNotAnError(t *testing.T) {
	log, logs := debugLog()
	v := &apptest.Viewer{Err: fmt.Errorf("begin: %w", context.Canceled)}
	h := httpapi.New(v, &apptest.Feed{Sub: apptest.NewSubscription()}, nil, log, nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1/api/v1/entries", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	// A client that half-closed its connection is still reading: it must get
	// an error, never an empty success.
	if rec.Code != http.StatusInternalServerError || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("status %d, content type %q, want 500 problem", rec.Code, rec.Header().Get("Content-Type"))
	}
	if strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("a client cancellation was logged as an error: %s", logs)
	}
	if !strings.Contains(logs.String(), "level=DEBUG") {
		t.Errorf("the cancellation was not logged at debug: %q", logs)
	}
}

// brokenWriter is a ResponseWriter whose connection fails on every write.
type brokenWriter struct {
	header          http.Header
	statuses, bytes int
}

func (w *brokenWriter) Header() http.Header       { return w.header }
func (w *brokenWriter) WriteHeader(int)           { w.statuses++ }
func (w *brokenWriter) Write([]byte) (int, error) { w.bytes++; return 0, errors.New("broken pipe") }

func TestNothingIsWrittenAfterTheResponseStarted(t *testing.T) {
	log, logs := debugLog()
	v := &apptest.Viewer{Page: ledger.Page{}}
	h := httpapi.New(v, &apptest.Feed{Sub: apptest.NewSubscription()}, nil, log, nil)

	w := &brokenWriter{header: http.Header{}}
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/entries", nil))

	if w.statuses != 1 || w.bytes != 1 {
		t.Errorf("WriteHeader called %d times and Write %d times, want once each", w.statuses, w.bytes)
	}
	if strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("a broken connection was logged as an error: %s", logs)
	}
}
