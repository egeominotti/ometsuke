package httpapi_test

import (
	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDecisionIDsMustBePositiveDecimal(t *testing.T) {
	h := httpapi.New(httpapi.Deps{})
	for _, id := range []string{"abc", "-1", "0", "+1", "999999999999999999999"} {
		req := httptest.NewRequest(http.MethodGet, "http://localhost/api/v1/decisions/"+id, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%q: status %d", id, w.Code)
		}
	}
}

func TestDeskReadsAndStrictMutations(t *testing.T) {
	store := porttest.NewStore()
	svc := cases.New(store, time.Now, "operator", nil)
	h := httpapi.New(httpapi.Deps{Desk: cases.NewDesk(svc, nil, false), Token: testToken})
	for _, tt := range []struct {
		path   string
		status int
		body   string
	}{
		{"/decisions", 200, `"waiting":[]`}, {"/decisions/overview", 200, "No cases are awaiting review"}, {"/decisions/999999", 404, "not_found"},
		{"/insights/process?exec_id=missing", 200, "{}"}, {"/entries/absent/insight", 200, "{}"}, {"/insights/process?exec_id=", 400, "invalid"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, origin+"/api/v1"+tt.path, nil))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.body) {
			t.Errorf("%s: %d %s", tt.path, rec.Code, rec.Body)
		}
	}
	for _, tt := range []struct {
		path, body string
		status     int
	}{
		{"seal", `{"verdict":"machine","reason":"test"}`, 400}, {"seal", `{"verdict":"approved","reason":"test","by":"someone"}`, 400}, {"seal", `{"verdict":"approved","reason":"test"}`, 404},
		{"questions", `{"question":"` + strings.Repeat("é", 501) + `"}`, 400}, {"questions", `{"question":"Which entry?"}`, 503},
	} {
		rec := post(h, "/api/v1/decisions/1/"+tt.path, tt.body)
		if rec.Code != tt.status {
			t.Errorf("%s: %d %s", tt.path, rec.Code, rec.Body)
		}
	}
	req := mutation(`{"verdict":"rejected","reason":"test"}`)
	req.URL.Path = "/api/v1/decisions/1/seal"
	req.Header.Set("Origin", "https://other.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Errorf("cross-origin seal: %d", rec.Code)
	}
}
