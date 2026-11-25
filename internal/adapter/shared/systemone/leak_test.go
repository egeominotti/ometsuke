package systemone_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// marker is response text that must never reach an error.
const marker = "MARKER-7f3a"

// echoes are the forms in which a service might echo the key.
func echoes() map[string]string {
	half := len(key) / 2
	return map[string]string{
		"literal":     key,
		"url-encoded": url.QueryEscape(key),
		"u-escaped":   uEscaped(key),
		"split":       key[:half] + " " + key[half:],
	}
}

// fragments are what must not appear in an error's words or in a log.
func fragments() []string {
	half := len(key) / 2
	return []string{key, url.QueryEscape(key), key[:half], key[half:], uEscaped(key[:4]), marker}
}

// uEscaped is s with every character written as a JSON \u escape.
func uEscaped(s string) string {
	var u strings.Builder
	for _, r := range s {
		fmt.Fprintf(&u, "\\u%04x", r)
	}
	return u.String()
}

func checkNoLeak(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: no error", what)
	}
	title, detail, _ := errs.Words(err)
	var log bytes.Buffer
	slog.New(slog.NewTextHandler(&log, nil)).Error("judge", "err", err)
	for _, text := range []string{err.Error(), title, detail, log.String()} {
		for _, f := range fragments() {
			if strings.Contains(text, f) {
				t.Errorf("%s: %q holds %q", what, text, f)
			}
		}
	}
}

func TestErrorsQuoteNothingTheJudgeSent(t *testing.T) {
	t.Parallel()
	for form, echo := range echoes() {
		for _, rp := range []reply{
			{400, `{"detail":"` + marker + ` ` + echo + `"}`, nil},
			{400, `{"detail":{"error_type":"max_tokens_exceeded","message":"` + marker + echo + `"}}`, nil},
			{401, `{"detail":"` + marker + echo + `"}`, nil},
			{404, marker + echo, nil},
			{429, `{"detail":"` + marker + echo + `"}`, nil},
			{500, `{"detail":["` + marker + `","` + echo + `"]}`, nil},
			{307, marker + echo, map[string]string{"Location": "https://example.com/" + url.PathEscape(echo)}},
			{200, `{"model":"` + echo + `","answers":{"q":{"type":"` + marker + echo + `","noul":0.5}}}`, nil},
			{200, `{"answers":{"q":{"type":"noul","noul":"` + marker + echo + `"}}}`, nil},
			{200, `{"answers":` + marker + echo + `}`, nil},
			{200, marker + echo, nil},
		} {
			_, err := serve(t, rp).ask()
			checkNoLeak(t, fmt.Sprintf("%s echo in a %d %.40s", form, rp.status, rp.body), err)
		}
	}
}

func TestAnotherModelQuotesNoKey(t *testing.T) {
	t.Parallel()
	for form, echo := range echoes() {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintf(w, `{"model":"%s","answers":{"q":{"type":"noul","noul":0.5}}}`, echo)
		}))
		j, err := systemone.NewJudge("jev", srv.URL, "/v1/systemone", "TYPESAFE_API_KEY", func() string { return key })
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = j.Judge(context.Background(), model, "p", "d")
		checkNoLeak(t, form+" echo as the model", err)
		if err == nil || !strings.Contains(err.Error(), "asked "+model+", answered as another model") {
			t.Errorf("%s echo as the model: %v; want it to say it answered as another model", form, err)
		}
		srv.Close()
	}
}

func TestAnotherModelIsNamedWhenItIsAName(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"model":"jev-1.13.0","answers":{"q":{"type":"noul","noul":0.5}}}`)
	}))
	defer srv.Close()
	j, _ := systemone.NewJudge("jev", srv.URL, "/v1/systemone", "TYPESAFE_API_KEY", func() string { return key })
	if _, _, err := j.Judge(context.Background(), model, "p", "d"); err == nil || !strings.Contains(err.Error(), "asked jev-1.14.0, answered as jev-1.13.0") {
		t.Errorf("answered as jev-1.13.0: %v", err)
	}
}
