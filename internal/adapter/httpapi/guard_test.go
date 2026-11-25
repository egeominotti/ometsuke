package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
)

// testToken is the mutation token of the servers these tests build.
const testToken = "Q2VYHBRK7TZ3M5XWJ4DNPAFLC6"

const origin = "http://127.0.0.1:7070"

// inner records what reached the handler behind the guard.
type inner struct {
	calls int
	body  []byte
}

func (h *inner) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.calls++
	h.body, _ = io.ReadAll(r.Body)
	w.WriteHeader(http.StatusNoContent)
}

// mutation is a POST to the console that passes every check; each test
// changes one thing.
func mutation(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, origin+"/events", strings.NewReader(body))
	req.Header.Set("Origin", origin)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Ometsuke-Token", testToken)
	return req
}

// send serves req by a server with token behind which h answers.
func send(t *testing.T, token string, h *inner, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	srv := httpapi.New(httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: discardLog(), Console: h, Token: token})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

// refused checks that rec is the problem of status and code, and that
// nothing reached the handler.
func refused(t *testing.T, rec *httptest.ResponseRecorder, h *inner, status int, code apitypes.ProblemCode) {
	t.Helper()
	var p apitypes.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	if rec.Code != status || p.Code == nil || *p.Code != code || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("answer %d %+v (%s), want %d with code %s", rec.Code, p, rec.Header().Get("Content-Type"), status, code)
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("the refusal lacks the security headers")
	}
	if strings.Contains(rec.Body.String(), testToken) {
		t.Error("the refusal repeats the token")
	}
	if h.calls != 0 {
		t.Errorf("the handler was called %d times", h.calls)
	}
}

func TestACrossOriginPostIsRefused(t *testing.T) {
	for name, set := range map[string]func(*http.Request){
		"another site": func(r *http.Request) {
			r.Header.Set("Origin", "https://evil.example")
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		},
		"another site, no fetch": func(r *http.Request) { r.Header.Set("Origin", "https://evil.example"); r.Header.Del("Sec-Fetch-Site") },
		"same site":              func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") },
		"another loopback port":  func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:5000"); r.Header.Del("Sec-Fetch-Site") },
		"another scheme":         func(r *http.Request) { r.Header.Set("Origin", "https://127.0.0.1:7070") },
		"an opaque origin":       func(r *http.Request) { r.Header.Set("Origin", "null") },
		"an origin with a path":  func(r *http.Request) { r.Header.Set("Origin", origin+"/x") },
		"two origins":            func(r *http.Request) { r.Header.Add("Origin", origin) },
		"no Origin":              func(r *http.Request) { r.Header.Del("Origin") },
		"no Origin or fetch":     func(r *http.Request) { r.Header.Del("Origin"); r.Header.Del("Sec-Fetch-Site") },
	} {
		t.Run(name, func(t *testing.T) {
			h := &inner{}
			req := mutation(`{}`)
			set(req)
			refused(t, send(t, testToken, h, req), h, http.StatusForbidden, apitypes.ProblemCodeForbiddenOrigin)
		})
	}
}

func TestAPostWithoutTheTokenIsRefused(t *testing.T) {
	for name, tc := range map[string]struct{ server, sent string }{
		"no token":            {testToken, ""},
		"another token":       {testToken, "AAAAAAAAAAAAAAAAAAAAAAAAAA"},
		"a prefix":            {testToken, testToken[:10]},
		"a longer token":      {testToken, testToken + "A"},
		"a server without":    {"", ""},
		"a server without, 2": {"", testToken},
	} {
		t.Run(name, func(t *testing.T) {
			h := &inner{}
			req := mutation(`{}`)
			if tc.sent == "" {
				req.Header.Del("Ometsuke-Token")
			} else {
				req.Header.Set("Ometsuke-Token", tc.sent)
			}
			refused(t, send(t, tc.server, h, req), h, http.StatusForbidden, apitypes.ProblemCodeForbiddenToken)
		})
	}
}

func TestAFormPostIsRefused(t *testing.T) {
	for _, ctype := range []string{"application/x-www-form-urlencoded", "multipart/form-data; boundary=x", "text/plain", "", "application/json-seq", "application/problem+json", "json"} {
		t.Run(ctype, func(t *testing.T) {
			h := &inner{}
			req := mutation(`{}`)
			req.Header.Set("Content-Type", ctype)
			refused(t, send(t, testToken, h, req), h, http.StatusUnsupportedMediaType, apitypes.ProblemCodeNotJSON)
		})
	}
}

func TestMoreThanOneContentTypeIsRefused(t *testing.T) {
	h := &inner{}
	req := mutation(`{}`)
	req.Header.Add("Content-Type", "application/json")
	refused(t, send(t, testToken, h, req), h, http.StatusUnsupportedMediaType, apitypes.ProblemCodeNotJSON)
}

// TestRefusalsAreLoggedOncePerSecondWithoutTheToken: a burst of refusals
// leaves one line per code, and no line carries the token, the one sent or
// the server's.
func TestRefusalsAreLoggedOncePerSecondWithoutTheToken(t *testing.T) {
	log, logs := debugLog()
	srv := httpapi.New(httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: log, Console: &inner{}, Token: testToken})
	for range 50 {
		for _, set := range []func(*http.Request){
			func(r *http.Request) { r.Header.Del("Origin") },
			func(r *http.Request) { r.Header.Set("Ometsuke-Token", testToken+"x") },
			func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
		} {
			req := mutation(`{}`)
			set(req)
			srv.ServeHTTP(httptest.NewRecorder(), req)
		}
	}
	text := logs.String()
	for _, code := range []string{"forbidden_origin", "forbidden_token", "not_json"} {
		if n := strings.Count(text, "code="+code); n != 1 {
			t.Errorf("%d lines for %s, want 1:\n%s", n, code, text)
		}
	}
	if strings.Contains(text, testToken) {
		t.Errorf("a log line carries the token:\n%s", text)
	}
}

func TestASameOriginJSONPostPasses(t *testing.T) {
	for name, set := range map[string]func(*http.Request){
		"as the console sends it": func(*http.Request) {},
		"with a charset":          func(r *http.Request) { r.Header.Set("Content-Type", "application/json; charset=utf-8") },
		"in capitals":             func(r *http.Request) { r.Header.Set("Content-Type", "Application/JSON") },
		"without Sec-Fetch-Site":  func(r *http.Request) { r.Header.Del("Sec-Fetch-Site") },
		"on localhost": func(r *http.Request) {
			r.Host = "localhost:7070"
			r.Header.Set("Origin", "http://localhost:7070")
		},
		"on IPv6": func(r *http.Request) { r.Host = "[::1]:7070"; r.Header.Set("Origin", "http://[::1]:7070") },
	} {
		t.Run(name, func(t *testing.T) {
			h := &inner{}
			req := mutation(`{"reason":"seen"}`)
			set(req)
			rec := send(t, testToken, h, req)
			if rec.Code != http.StatusNoContent || h.calls != 1 || string(h.body) != `{"reason":"seen"}` {
				t.Errorf("answer %d %q, handler called %d times with %q", rec.Code, rec.Body, h.calls, h.body)
			}
		})
	}
}

func TestEveryMethodThatChangesSomethingIsGuarded(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, "PROPFIND"} {
		h := &inner{}
		req := mutation(`{}`)
		req.Method = method
		req.Header.Del("Origin")
		refused(t, send(t, testToken, h, req), h, http.StatusForbidden, apitypes.ProblemCodeForbiddenOrigin)
	}
}

func TestABodyOverOneMebibyteIsRefused(t *testing.T) {
	big := bytes.Repeat([]byte("a"), 1<<20+1)
	for name, length := range map[string]int64{"declared": int64(len(big)), "chunked": -1} {
		t.Run(name, func(t *testing.T) {
			h := &inner{}
			req := mutation("")
			req.Body = io.NopCloser(bytes.NewReader(big))
			req.ContentLength = length
			refused(t, send(t, testToken, h, req), h, http.StatusRequestEntityTooLarge, apitypes.ProblemCodeTooLarge)
		})
	}
	h := &inner{}
	req := mutation(string(big[:1<<20]))
	if rec := send(t, testToken, h, req); rec.Code != http.StatusNoContent || len(h.body) != 1<<20 {
		t.Errorf("a body of exactly 1 MiB: answer %d, %d bytes reached the handler", rec.Code, len(h.body))
	}
}

func TestReadsPassUntouched(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		h := &inner{}
		req := httptest.NewRequest(method, origin+"/events", nil)
		req.Header.Set("Origin", "https://evil.example")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Content-Type", "text/plain")
		if rec := send(t, "", h, req); rec.Code != http.StatusNoContent || h.calls != 1 {
			t.Errorf("%s with a cross-site Origin: answer %d, handler called %d times", method, rec.Code, h.calls)
		}
	}
}

// TestTheAPIIsGuardedToo checks that a mutation under /api is refused before
// the router, and that one that passes reaches it.
func TestTheAPIIsGuardedToo(t *testing.T) {
	h := &inner{}
	req := mutation(`{}`)
	req.URL.Path = "/api/v1/entries"
	req.Header.Del("Ometsuke-Token")
	refused(t, send(t, testToken, h, req), h, http.StatusForbidden, apitypes.ProblemCodeForbiddenToken)

	req = mutation(`{}`)
	req.URL.Path = "/api/v1/entries"
	if rec := send(t, testToken, h, req); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("a guarded POST to a read: answer %d, want the router's 405", rec.Code)
	}
}
