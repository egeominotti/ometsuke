package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
)

func TestAlertSettingsRejectInvalidJSONBeforeSaving(t *testing.T) {
	h := httpapi.New(httpapi.Deps{Token: testToken})
	for _, body := range []string{
		`{}`, `{"enabled":null}`, `{"enabled":"false"}`, `{"enabled":false,"webhook_url":null}`,
		`{"enabled":true,"expected_revision":null}`, `{"enabled":false,"url":"secret"}`, `{"enabled":false,"enabled":true}`,
	} {
		req := mutation(body)
		req.Method, req.URL.Path = http.MethodPut, "/api/v1/alerts/settings"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		problem(t, rec.Result(), rec.Body.Bytes(), http.StatusBadRequest, "Invalid request")
	}
}

func TestEmailReceiptResolutionRequiresOperatorAndStrictBody(t *testing.T) {
	h := httpapi.New(httpapi.Deps{Token: testToken})
	path := "/api/v1/alerts/" + strings.Repeat("a", 64) + "/email/resolve"
	valid := `{"expected_attempts":1,"expected_revision":"1","resolution":"delivered"}`
	unsigned := httptest.NewRequest(http.MethodPost, origin+path, strings.NewReader(valid))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, unsigned)
	if w.Code != http.StatusForbidden {
		t.Fatalf("unsigned resolution returned %d", w.Code)
	}
	for _, input := range []string{`{}`, `{"expected_attempts":null,"expected_revision":"1","resolution":"retry"}`,
		`{"expected_attempts":1,"expected_revision":"1"}`, `{"expected_attempts":1,"expected_revision":"1","resolution":"retry","force":true}`} {
		rec := post(h, path, input)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid resolution %s returned %d", input, rec.Code)
		}
	}
	if rec := post(h, path, valid); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("valid request without an alert service returned %d", rec.Code)
	}
}
