package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// agentServer serves the API with a as its agent; a nil a leaves it out.
func agentServer(a *apptest.AgentControl) http.Handler {
	d := httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: discardLog(), Token: testToken}
	if a != nil {
		d.Agent = a
	}
	return httpapi.New(d)
}

// post sends a guarded POST of body to path.
func post(h http.Handler, path, body string) *httptest.ResponseRecorder {
	req := mutation(body)
	req.URL.Path = path
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func problemOf(t *testing.T, rec *httptest.ResponseRecorder) apitypes.Problem {
	t.Helper()
	var p apitypes.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	return p
}

func TestGetAgentInEachState(t *testing.T) {
	since := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		conn health.Connection
		want string
	}{
		{health.Connection{State: health.ConnNone}, `{"filter":"","socket":"","state":"none"}`},
		{health.Connection{State: health.ConnConnecting, Socket: "unix:///s", Since: since}, `{"filter":"","since":"2026-11-25T12:00:00Z","socket":"unix:///s","state":"connecting"}`},
		{health.Connection{State: health.ConnConnected, Socket: "unix:///s", Since: since, Filter: "true"}, `{"filter":"true","since":"2026-11-25T12:00:00Z","socket":"unix:///s","state":"connected"}`},
		{health.Connection{State: health.ConnReconnecting, Socket: "unix:///s", Since: since, Problem: "no socket at /s: is Tetragon running?"},
			`{"filter":"","problem":"no socket at /s: is Tetragon running?","since":"2026-11-25T12:00:00Z","socket":"unix:///s","state":"reconnecting"}`},
		{health.Connection{State: health.ConnReplay}, `{"filter":"","socket":"","state":"replay"}`},
	} {
		h := agentServer(&apptest.AgentControl{Conn: tc.conn})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, origin+"/api/v1/agent", nil))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != tc.want {
			t.Errorf("%s: %d %s, want 200 %s", tc.conn.State, rec.Code, rec.Body, tc.want)
		}
	}
}

func TestConnectAgentAnswers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		title  string
		detail string
	}{
		{"connected", nil, http.StatusNoContent, "", ""},
		{"invalid", errs.Invalid("Not a Tetragon socket", "Give unix:// followed by an absolute path."), http.StatusBadRequest, "Not a Tetragon socket", "Give unix:// followed by an absolute path."},
		{"replaying", errs.Conflict("This instance replays a recording.", ""), http.StatusConflict, "This instance replays a recording.", ""},
		{"unreachable", errs.Unavailable("Tetragon did not answer", "no socket at /run/x.sock: is Tetragon running?"), http.StatusBadGateway, "Tetragon did not answer", "no socket at /run/x.sock: is Tetragon running?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &apptest.AgentControl{Err: tc.err}
			rec := post(agentServer(a), "/api/v1/agent/connect", `{"socket":"unix:///run/x.sock"}`)
			if rec.Code != tc.status {
				t.Fatalf("status %d (%s), want %d", rec.Code, rec.Body, tc.status)
			}
			if !slices.Equal(a.Sockets(), []string{"unix:///run/x.sock"}) {
				t.Errorf("Connect asked for %v", a.Sockets())
			}
			if tc.status == http.StatusNoContent {
				if rec.Body.Len() != 0 {
					t.Errorf("204 with a body: %q", rec.Body)
				}
				return
			}
			p := problemOf(t, rec)
			detail := ""
			if p.Detail != nil {
				detail = *p.Detail
			}
			if p.Title != tc.title || detail != tc.detail {
				t.Errorf("problem %q, %q; want %q, %q", p.Title, detail, tc.title, tc.detail)
			}
		})
	}
}

func TestConnectAgentRefusesABodyThatIsNotItsSchema(t *testing.T) {
	for _, body := range []string{`{"socket":"unix:///run/x.sock","extra":1}`, `{"SOCKET":"unix:///run/x.sock"}`, `{"socket":"a","socket":"b"}`, `[]`, `"x"`, `{`} {
		a := &apptest.AgentControl{}
		rec := post(agentServer(a), "/api/v1/agent/connect", body)
		if rec.Code != http.StatusBadRequest || len(a.Sockets()) != 0 {
			t.Errorf("%s: %d, Connect asked %d times; want 400 and none", body, rec.Code, len(a.Sockets()))
		}
	}
}

func TestABodyRefusalSaysWhatIsWrongInWords(t *testing.T) {
	for _, tc := range []struct{ path, body, detail string }{
		{"/api/v1/agent/connect", `null`, "The body must be one JSON object."},
		{"/api/v1/session", `null`, "The body must be one JSON object."},
		{"/api/v1/agent/connect", `{}`, "socket is required."},
		{"/api/v1/agent/connect", `{"socket":"unix:///s","x":1}`, "The body names a property the operation does not take, names one twice, or gives one a value of the wrong type."},
		{"/api/v1/agent/connect", `{"socket":7}`, "The body names a property the operation does not take, names one twice, or gives one a value of the wrong type."},
		{"/api/v1/session", `{"x":1}`, "The body must be an empty object, {}."},
		{"/api/v1/agent/connect", `[]`, "The body must be one JSON object."},
		{"/api/v1/agent/connect", `{`, "The body must be one JSON object."},
	} {
		a := &apptest.AgentControl{}
		rec := post(agentServer(a), tc.path, tc.body)
		p := problemOf(t, rec)
		if rec.Code != http.StatusBadRequest || p.Title != "Invalid request" || p.Detail == nil || *p.Detail != tc.detail {
			t.Errorf("%s %s: %d %+v, want 400 %q", tc.path, tc.body, rec.Code, p.Detail, tc.detail)
		}
		if len(a.Sockets()) != 0 {
			t.Errorf("%s %s reached Connect", tc.path, tc.body)
		}
	}
}

func TestConnectAgentIsAPost(t *testing.T) {
	rec := httptest.NewRecorder()
	agentServer(&apptest.AgentControl{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, origin+"/api/v1/agent/connect", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/v1/agent/connect = %d, want 405", rec.Code)
	}
}

func TestConnectAgentPassesTheGuard(t *testing.T) {
	a := &apptest.AgentControl{}
	req := mutation(`{"socket":"unix:///run/x.sock"}`)
	req.URL.Path = "/api/v1/agent/connect"
	req.Header.Del("Ometsuke-Token")
	rec := httptest.NewRecorder()
	agentServer(a).ServeHTTP(rec, req)
	if p := problemOf(t, rec); rec.Code != http.StatusForbidden || p.Code == nil || *p.Code != apitypes.ProblemCodeForbiddenToken {
		t.Errorf("without a token: %d %+v, want 403 forbidden_token", rec.Code, p)
	}
	if len(a.Sockets()) != 0 {
		t.Error("Connect was asked without a token")
	}
}

func TestWithoutAnAgentTheOperationsAreNotBuilt(t *testing.T) {
	h := agentServer(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, origin+"/api/v1/agent", nil))
	if p := problemOf(t, rec); rec.Code != http.StatusServiceUnavailable || p.Title != "Not built yet" {
		t.Errorf("getAgent without an agent: %d %+v", rec.Code, p)
	}
	if rec := post(h, "/api/v1/agent/connect", `{"socket":"unix:///run/x.sock"}`); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("connectAgent without an agent: %d", rec.Code)
	}
}

func TestCheckSession(t *testing.T) {
	h := agentServer(nil)
	if rec := post(h, "/api/v1/session", `{}`); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("with this run's token: %d %q, want 204", rec.Code, rec.Body)
	}
	for _, body := range []string{`{"x":1}`, `[]`} {
		if rec := post(h, "/api/v1/session", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", body, rec.Code)
		}
	}
	req := mutation(`{}`)
	req.URL.Path = "/api/v1/session"
	req.Header.Set("Ometsuke-Token", strings.Repeat("A", len(testToken)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	p := problemOf(t, rec)
	if rec.Code != http.StatusForbidden || p.Code == nil || *p.Code != apitypes.ProblemCodeForbiddenToken {
		t.Errorf("with another token: %d %+v, want 403 forbidden_token", rec.Code, p)
	}
	if p.Detail == nil || !strings.Contains(*p.Detail, "standard error") || !strings.Contains(*p.Detail, "operator.url in the data directory") {
		t.Errorf("the refusal does not say to open the link: %+v", p.Detail)
	}
}
