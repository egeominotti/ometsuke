package httpapi_test

import (
	"net/http"
	"net/http/httptest"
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
