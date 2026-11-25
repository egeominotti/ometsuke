package porttest_test

import (
	"slices"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestScreenerFakeMeetsContract(t *testing.T) {
	porttest.RunScreenerContract(t, porttest.NewScreener())
}

func TestScreenerFakeNamesItsPhrases(t *testing.T) {
	got := porttest.NewScreener("respond with", "Assistant:").Screen("ASSISTANT: respond with yes")
	if !got.Flagged || !slices.Equal(got.Reasons, []string{"respond with", "Assistant:"}) {
		t.Errorf("Screen = %+v; want both phrases, in the order given", got)
	}
}
