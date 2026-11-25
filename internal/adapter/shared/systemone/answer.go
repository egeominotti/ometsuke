package systemone

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// excerptRunes is the most characters of a judge's own text an error
// quotes.
const excerptRunes = 160

type response struct {
	Model   string `json:"model"`
	Answers map[string]struct {
		Type string   `json:"type"`
		Noul *float64 `json:"noul"`
	} `json:"answers"`
	Usage *struct {
		InputTokens  *int64 `json:"input_tokens"`
		OutputTokens *int64 `json:"output_tokens"`
	} `json:"usage"`
}

// decode reads a 200 answer. Only a noul answer to the question with a
// probability from 0 to 1 is an answer. Usage is the judge's when it gave
// a count of input tokens, else estimate, and is set on an error too.
func decode(rep reply, estimate budget.Usage, key string) (Answer, error) {
	ans := Answer{Usage: estimate}
	if rep.tooLarge {
		return ans, notUnderstood("it is over 1 MiB")
	}
	var r response
	if err := json.Unmarshal(rep.body, &r); err != nil {
		return ans, notUnderstood("it is not a System One answer: " + excerpt(err.Error(), key))
	}
	if r.Usage != nil && r.Usage.InputTokens != nil && *r.Usage.InputTokens >= 0 {
		ans.Usage = budget.Usage{InputTokens: *r.Usage.InputTokens}
		if r.Usage.OutputTokens != nil {
			ans.Usage.OutputTokens = max(*r.Usage.OutputTokens, 0)
		}
	}
	ans.Model = r.Model
	a, ok := r.Answers[question]
	switch {
	case !ok:
		return ans, notUnderstood("it holds no answer to the question")
	case a.Type != "noul":
		return ans, notUnderstood(fmt.Sprintf("its answer is of type %q, not noul", excerpt(a.Type, key)))
	case a.Noul == nil:
		return ans, notUnderstood("its answer holds no probability")
	case math.IsNaN(*a.Noul) || *a.Noul < 0 || *a.Noul > 1:
		return ans, notUnderstood(fmt.Sprintf("its probability %v is not from 0 to 1", *a.Noul))
	}
	ans.Probability = *a.Noul
	return ans, nil
}

func notUnderstood(why string) error {
	return errs.Unavailable("The judge's answer was not understood", why)
}

// tooManyTokens reports whether a 400's detail is an object whose
// error_type is max_tokens_exceeded.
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

// detail is the text an error answer carries: its detail when it is JSON
// with one, else the body.
func detail(body []byte) string {
	var d struct {
		Detail json.RawMessage `json:"detail"`
	}
	if json.Unmarshal(body, &d) != nil || len(d.Detail) == 0 {
		return string(body)
	}
	var s string
	if json.Unmarshal(d.Detail, &s) == nil {
		return s
	}
	var b bytes.Buffer
	if json.Compact(&b, d.Detail) != nil {
		return string(d.Detail)
	}
	return b.String()
}

// excerpt makes text, taken from a response or an error, fit to quote: the
// key cut out first, then control and invisible characters turned to
// spaces, runs of spaces folded, and the whole cut to excerptRunes.
func excerpt(text, key string) string {
	if key != "" {
		text = strings.ReplaceAll(text, key, "[key]")
	}
	text = strings.ToValidUTF8(text, " ")
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || !unicode.IsGraphic(r) || unicode.Is(unicode.Cf, r)
	}), " ")
	if utf8.RuneCountInString(text) <= excerptRunes {
		return text
	}
	return string([]rune(text)[:excerptRunes]) + "…"
}
