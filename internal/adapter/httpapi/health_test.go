package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// healthServer serves the API with h as its health; a nil h leaves it out.
func healthServer(h *apptest.Health) http.Handler {
	d := httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: discardLog(), Token: testToken}
	if h != nil {
		d.Health = h
	}
	return httpapi.New(d)
}

// loopbackGet is a GET of path from the console's own host.
func loopbackGet(path string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = "127.0.0.1:7070"
	return req
}

func getBody(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, loopbackGet(path))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func TestGetHealthAnswersTheReport(t *testing.T) {
	h := healthServer(&apptest.Health{Rep: healths.Report{
		Summary: words.Sentence{words.Text("Tetragon is connected and keeping up.")},
		Stages:  []healths.StageRow{{Stage: "Ometsuke ledger", What: "w", Load: "0 in 15 minutes", Tone: words.Success}},
	}})
	code, body := getBody(t, h, "/api/v1/health")
	if code != http.StatusOK || !strings.Contains(body, `"stages":[{"load":"0 in 15 minutes","lost":{"at":null,"count":0}`) ||
		!strings.Contains(body, `"summary":[{"kind":"text","text":"Tetragon is connected and keeping up."}]`) {
		t.Errorf("getHealth = %d %s", code, body)
	}
}

func TestGetHealthWithoutAnAgentIsNotConfigured(t *testing.T) {
	h := healthServer(&apptest.Health{Err: errs.NotConfigured("Not connected to Tetragon", "Start Ometsuke with -tetragon.")})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, loopbackGet("/api/v1/health"))
	p := problemOf(t, rec)
	if rec.Code != http.StatusServiceUnavailable || p.Code == nil || *p.Code != "not_configured" || p.Title != "Not connected to Tetragon" {
		t.Errorf("getHealth = %d %+v", rec.Code, p)
	}
}

func TestGetStatusAnswersTheReadings(t *testing.T) {
	h := healthServer(&apptest.Health{In: healths.Instruments{Tetragon: &healths.Reading{Text: "replaying a recording", Tone: words.Info}}})
	code, body := getBody(t, h, "/api/v1/status")
	if code != http.StatusOK || body != `{"tetragon":{"text":"replaying a recording","tone":"info"}}` {
		t.Errorf("getStatus = %d %s", code, body)
	}
}

func TestGetHealthOverviewAnswersTheClause(t *testing.T) {
	h := healthServer(&apptest.Health{Clause: healths.Clause{words.Toned(words.Success, "None were lost.")}})
	code, body := getBody(t, h, "/api/v1/health/overview")
	if code != http.StatusOK || body != `{"clause":[{"kind":"tone","text":"None were lost.","tone":"success"}]}` {
		t.Errorf("getHealthOverview = %d %s", code, body)
	}
}

func TestHealthIsNotBuiltWithoutItsArea(t *testing.T) {
	h := healthServer(nil)
	for _, path := range []string{"/api/v1/health", "/api/v1/status", "/api/v1/health/overview"} {
		if code, _ := getBody(t, h, path); code != http.StatusServiceUnavailable {
			t.Errorf("%s without health = %d, want 503", path, code)
		}
	}
}
