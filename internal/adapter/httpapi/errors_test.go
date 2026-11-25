package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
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
	h := httpapi.New(httpapi.Deps{Viewer: v, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: log, Token: testToken})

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
	h := httpapi.New(httpapi.Deps{Viewer: v, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: log, Token: testToken})

	w := &brokenWriter{header: http.Header{}}
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/entries", nil))

	if w.statuses != 1 || w.bytes != 1 {
		t.Errorf("WriteHeader called %d times and Write %d times, want once each", w.statuses, w.bytes)
	}
	if strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("a broken connection was logged as an error: %s", logs)
	}
}

// TestEachErrorHasItsProblem follows the table of contract section 1: the
// status, the code and the title of each error, and the words of an error
// that carries its own.
func TestEachErrorHasItsProblem(t *testing.T) {
	code := func(c apitypes.ProblemCode) *apitypes.ProblemCode { return &c }
	for _, tc := range []struct {
		err    error
		status int
		code   *apitypes.ProblemCode
		title  string
		detail string // "-" for none
	}{
		{fmt.Errorf("limit 0: %w", errs.ErrInvalid), 400, code(apitypes.ProblemCodeInvalid), "Invalid request", "limit 0: invalid"},
		{fmt.Errorf("connect: %w", errs.Invalid("Not a Tetragon socket", "Give unix:// and an absolute path.")), 400, code(apitypes.ProblemCodeInvalid), "Not a Tetragon socket", "Give unix:// and an absolute path."},
		{fmt.Errorf("no reason: %w", errs.ErrSealRequired), 400, code(apitypes.ProblemCodeSealRequired), "A seal needs a reason", "no reason: seal required"},
		{fmt.Errorf("entry 9: %w", errs.ErrNotFound), 404, code(apitypes.ProblemCodeNotFound), "Not found", "entry 9: not found"},
		{errs.Conflict("Case 0142 is already sealed", "Sealed by ada."), 409, code(apitypes.ProblemCodeConflict), "Case 0142 is already sealed", "Sealed by ada."},
		{fmt.Errorf("seal: %w", errs.ErrConflict), 409, code(apitypes.ProblemCodeConflict), "Conflict", "-"},
		{errs.ErrBudgetExhausted, 409, code(apitypes.ProblemCodeBudgetExhausted), "Today's budget is spent", "-"},
		{errs.Unavailable("Tetragon did not answer", "connection refused"), 502, code(apitypes.ProblemCodeUnavailable), "Tetragon did not answer", "connection refused"},
		{fmt.Errorf("dial: %w", errs.ErrUnavailable), 502, code(apitypes.ProblemCodeUnavailable), "A dependency did not answer", "-"},
		{
			fmt.Errorf("policies: %w", errs.NotConfigured("Not connected to Tetragon", "Start Ometsuke with -tetragon.")),
			503, code(apitypes.ProblemCodeNotConfigured), "Not connected to Tetragon", "Start Ometsuke with -tetragon.",
		},
		{errs.ErrNotConfigured, 503, code(apitypes.ProblemCodeNotConfigured), "Not configured", "-"},
		{errors.New("disk on fire at /var/lib/secret"), 500, nil, "Unavailable", "-"},
	} {
		t.Run(tc.err.Error(), func(t *testing.T) {
			v := &apptest.Viewer{Err: tc.err}
			h := httpapi.New(httpapi.Deps{Viewer: v, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: discardLog(), Token: testToken})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/entries", nil))
			var p apitypes.Problem
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
				t.Fatalf("decode %q: %v", rec.Body, err)
			}
			if rec.Code != tc.status || p.Status != tc.status || p.Title != tc.title {
				t.Errorf("answer %d %+v, want %d titled %q", rec.Code, p, tc.status, tc.title)
			}
			if (p.Code == nil) != (tc.code == nil) || (p.Code != nil && *p.Code != *tc.code) {
				t.Errorf("code = %v, want %v", deref(p.Code), deref(tc.code))
			}
			if got := deref(p.Detail); tc.detail == "-" && p.Detail != nil || tc.detail != "-" && got != tc.detail {
				t.Errorf("detail = %q, want %q", got, tc.detail)
			}
		})
	}
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func discardLog() *slog.Logger { return slog.New(slog.DiscardHandler) }
