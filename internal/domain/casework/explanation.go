package casework

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Claim cites evidence using the numbers shown to the operator.
type Claim struct {
	Text string `json:"text"`
	Refs []int  `json:"refs"`
}

type Explanation struct {
	Title  string
	Claims []Claim
	Model  string
	At     time.Time
}

func NewExplanation(title string, claims []Claim, evidence int, model string, at time.Time) (Explanation, error) {
	if strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > 120 {
		return Explanation{}, errs.Invalid("The explanation has an invalid title", "Use a title of 1 to 120 characters.")
	}
	if len(claims) == 0 || len(claims) > 12 {
		return Explanation{}, errs.Invalid("The explanation has an invalid number of claims", "Give 1 to 12 claims.")
	}
	out := make([]Claim, len(claims))
	for i, c := range claims {
		if strings.TrimSpace(c.Text) == "" || utf8.RuneCountInString(c.Text) > 600 {
			return Explanation{}, errs.Invalid("The explanation has an invalid claim", "Give 1 to 600 characters per claim.")
		}
		for _, n := range c.Refs {
			if n < 1 || n > evidence {
				return Explanation{}, errs.Invalid("The explanation cites an unknown entry", "Cite only the entries supplied.")
			}
		}
		out[i] = Claim{c.Text, slices.Clone(c.Refs)}
	}
	return Explanation{title, out, model, at}, nil
}

func (e Explanation) Backed() (backed, total int) {
	for _, c := range e.Claims {
		if len(c.Refs) > 0 {
			backed++
		}
	}
	return backed, len(e.Claims)
}
