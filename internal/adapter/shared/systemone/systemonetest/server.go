// Package systemonetest is a test helper, not part of Ometsuke: a System
// One service on httptest that speaks the wire both judges share, so that
// each judge's adapter runs the judges' contract on it. It is imported only
// from _test.go files (and may import porttest, another test helper);
// internal/archtest's TestHelpersOnlyInTests keeps it out of the binary.
package systemonetest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

// Key is the only key the service accepts.
const Key = "systemonetest-key-0123456789"

// Probability is what the service answers to every question.
const Probability = 0.94

// New builds a judge at baseURL, as jev.New and liquid.New do.
type New func(baseURL, keyName string, key func() string) (port.Judge, error)

// Fixture is the judges' contract fixture of the judge that newJudge
// builds: called name, posting to path with a key from keyName, pinned to
// model. Each judge it returns talks to its own test service.
func Fixture(name, path, keyName, model string, newJudge New) porttest.JudgeFixture {
	return porttest.JudgeFixture{
		Name: name, KeyName: keyName, Model: model,
		New: func(t *testing.T, c porttest.JudgeCase) (port.Judge, bool) {
			t.Helper()
			key := Key
			if c == porttest.JudgeWrongKey {
				key = "a-wrong-key"
			}
			srv := Serve(t, path, c == porttest.JudgeOtherModel)
			j, err := newJudge(srv.URL, keyName, func() string { return key })
			if err != nil {
				t.Fatalf("New(%s): %v", srv.URL, err)
			}
			return j, true
		},
	}
}

// Serve starts a service answering POST path for Key, closed when the test
// ends. It refuses another key with 401, a question longer than
// porttest.JudgeWindowChars with max_tokens_exceeded, and answers every
// noul question with Probability as the model asked, or as another model
// when otherModel is set.
func Serve(t *testing.T, path string, otherModel bool) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+Key {
			reply(w, http.StatusUnauthorized, map[string]any{"detail": "Invalid API key"})
			return
		}
		var req struct {
			Model     string `json:"model"`
			State     string `json:"state"`
			Questions map[string]struct {
				Type         string `json:"type"`
				Instructions string `json:"instructions"`
			} `json:"questions"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
			reply(w, http.StatusUnprocessableEntity, map[string]any{"detail": []any{map[string]string{"msg": err.Error(), "type": "json_invalid"}}})
			return
		}
		answers := map[string]any{}
		chars := len(req.State)
		for name, q := range req.Questions {
			if q.Type != "noul" {
				reply(w, http.StatusBadRequest, map[string]any{"detail": "only noul is served here"})
				return
			}
			chars = max(chars, len(req.State)+len(q.Instructions))
			answers[name] = map[string]any{"type": "noul", "noul": Probability}
		}
		if chars > porttest.JudgeWindowChars {
			reply(w, http.StatusBadRequest, map[string]any{"detail": map[string]string{"error_type": "max_tokens_exceeded", "message": "the question is too long"}})
			return
		}
		model := req.Model
		if otherModel {
			model += "-other"
		}
		reply(w, http.StatusOK, map[string]any{"model": model, "answers": answers,
			"usage": map[string]int{"input_tokens": max(chars/3, 1), "output_tokens": 0}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
