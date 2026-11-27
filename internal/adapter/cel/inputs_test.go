package cel

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

func TestStoredInputsFollowGlobalVariables(t *testing.T) {
	for expr, want := range map[string]port.PredicateInputs{
		`process.binary.endsWith("/entries") && process.container_id != "container"`: {},
		`container.name == "example" && size(entries) > 0`:                           {Container: true, Entries: true},
		`["x"].exists(container, container == "x")`:                                  {},
		`entries.exists(entries, entries.binary == "x")`:                             {Entries: true},
		`["x"].exists(entries, size(.entries) > 0)`:                                  {Entries: true},
	} {
		if got := compile(t, expr).Inputs(); got != want {
			t.Errorf("inputs of %s = %+v; want %+v", expr, got, want)
		}
	}
}
