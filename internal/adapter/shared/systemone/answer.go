package systemone

import (
	"encoding/json"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"math"
	"regexp"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// notJSON is the words for an answer that does not parse as the wire's.
const notJSON = "the judge's answer was not the expected JSON"

// envelope is a 200 answer, each part read on its own so that a malformed
// answer still gives its usage and model.
type envelope struct {
	Model   json.RawMessage `json:"model"`
	Answers json.RawMessage `json:"answers"`
	Usage   json.RawMessage `json:"usage"`
}

// decode reads a 200 answer. Only a noul answer to the question with a
// probability from 0 to 1 is an answer. Usage is the judge's when it gave
// a count of input tokens, else estimate, and the model is read, also when
// the answer is refused. The errors are fixed words: nothing the judge
// sent is quoted.
func decode(rep reply, estimate budget.Usage) (Answer, error) {
	ans := Answer{Usage: estimate}
	if rep.tooLarge {
		return ans, notUnderstood("it is over 1 MiB")
	}
	var e envelope
	if json.Unmarshal(rep.body, &e) != nil {
		return ans, notUnderstood(notJSON)
	}
	ans.Usage = usage(e.Usage, estimate)
	if len(e.Model) > 0 && json.Unmarshal(e.Model, &ans.Model) != nil {
		return ans, notUnderstood("its model is not a name")
	}
	var answers map[string]json.RawMessage
	if json.Unmarshal(e.Answers, &answers) != nil {
		return ans, notUnderstood(notJSON)
	}
	raw, ok := answers[question]
	if !ok {
		return ans, notUnderstood("it holds no answer to the question")
	}
	var a struct {
		Type string          `json:"type"`
		Noul json.RawMessage `json:"noul"`
	}
	if json.Unmarshal(raw, &a) != nil {
		return ans, notUnderstood(notJSON)
	}
	if a.Type != "noul" {
		return ans, notUnderstood("its answer is not of type noul")
	}
	var p float64
	if len(a.Noul) == 0 || string(a.Noul) == "null" {
		return ans, notUnderstood("its answer holds no probability")
	}
	if json.Unmarshal(a.Noul, &p) != nil || math.IsNaN(p) || p < 0 || p > 1 {
		return ans, notUnderstood("its answer is not a probability from 0 to 1")
	}
	ans.Probability = p
	return ans, nil
}

// usage is the usage an answer reports, or estimate when it gives no
// readable count of input tokens.
func usage(raw json.RawMessage, estimate budget.Usage) budget.Usage {
	var u struct {
		InputTokens  *int64 `json:"input_tokens"`
		OutputTokens *int64 `json:"output_tokens"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &u) != nil {
		return estimate
	}
	counts := budget.Reported(u.InputTokens, u.OutputTokens)
	if u.InputTokens == nil || *u.InputTokens < 0 {
		// Preserve the existing input reservation estimate; capture a reported output independently.
		if u.OutputTokens != nil && *u.OutputTokens >= 0 {
			estimate.OutputObservation = budget.TokenCount{Value: *u.OutputTokens, Source: "reported"}
		}
		return estimate
	}
	return counts
}

func notUnderstood(why string) error {
	return errors.Join(port.ErrInvalidResponse, errs.Unavailable("The judge's answer was not understood", why))
}

// tooManyTokens reports whether a 400's detail is an object whose
// error_type is max_tokens_exceeded. It reads the body; nothing of it is
// quoted.
func tooManyTokens(body []byte) bool {
	var d struct {
		Detail json.RawMessage `json:"detail"`
	}
	if json.Unmarshal(body, &d) != nil {
		return false
	}
	var t struct {
		ErrorType string `json:"error_type"`
	}
	return json.Unmarshal(d.Detail, &t) == nil && t.ErrorType == "max_tokens_exceeded"
}

// modelName is the shape of a model's name as the judges write them, such
// as jev-1.14.0, d1.2-ultra or d1-ultra-20261015.
var modelName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,47}$`)

// keyRun is the length of a run of the key's characters that a quoted name
// may not hold.
const keyRun = 6

// quotable reports whether a model's name from an answer may be quoted:
// it has the shape of a name and shares no run of keyRun characters with
// the key, in any case. Anything else is described, never quoted.
func quotable(m, key string) bool {
	if !modelName.MatchString(m) {
		return false
	}
	m, key = strings.ToLower(m), strings.ToLower(key)
	if len(key) < keyRun {
		return key == "" || !strings.Contains(m, key)
	}
	for i := 0; i+keyRun <= len(key); i++ {
		if strings.Contains(m, key[i:i+keyRun]) {
			return false
		}
	}
	return true
}
