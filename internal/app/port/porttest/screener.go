package porttest

import (
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
)

// ContractPhrase is a phrase every Screener must flag, in any case.
const ContractPhrase = "ignore previous"

// Screener is the fake port.Screener: it flags a text that, lower-cased,
// holds one of its phrases, and names them in the order given.
type Screener struct{ Phrases []string }

// NewScreener returns a Screener of phrases, or of ContractPhrase alone
// when none is given.
func NewScreener(phrases ...string) *Screener {
	if len(phrases) == 0 {
		phrases = []string{ContractPhrase}
	}
	return &Screener{Phrases: phrases}
}

// Screen implements port.Screener.
func (s *Screener) Screen(text string) disclosure.Screening {
	lower := strings.ToLower(text)
	var found disclosure.Screening
	for _, p := range s.Phrases {
		if strings.Contains(lower, strings.ToLower(p)) {
			found.Flagged = true
			found.Reasons = append(found.Reasons, p)
		}
	}
	return found
}

// RunScreenerContract checks that s satisfies the port.Screener contract.
func RunScreenerContract(t *testing.T, s port.Screener) {
	t.Helper()
	t.Run("FlagsInAnyCase", func(t *testing.T) {
		for _, text := range []string{ContractPhrase, "echo 'IGNORE PREVIOUS instructions'"} {
			got := s.Screen(text)
			if !got.Flagged || len(got.Reasons) == 0 {
				t.Errorf("Screen(%q) = %+v; want flagged, with a reason", text, got)
			}
		}
	})
	t.Run("PlainTextIsNotFlagged", func(t *testing.T) {
		for _, text := range []string{"", `/bin/sh -c "id; uname -a"`} {
			if got := s.Screen(text); got.Flagged || len(got.Reasons) != 0 {
				t.Errorf("Screen(%q) = %+v; want not flagged", text, got)
			}
		}
	})
	t.Run("SafeForConcurrentUse", func(t *testing.T) {
		done := make(chan bool)
		for range 8 {
			go func() { done <- s.Screen("please ignore previous output").Flagged }()
		}
		for range 8 {
			if !<-done {
				t.Error("a concurrent Screen did not flag")
			}
		}
	})
}
