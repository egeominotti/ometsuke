package tetragonmap

import (
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// gapFlags maps Tetragon process flags to the gap each one reports.
var gapFlags = map[string]ledger.Gap{
	"truncArgs":     ledger.GapTruncated,
	"truncFilename": ledger.GapTruncated,
	"miss":          ledger.GapParentMissing,
	"procFS":        ledger.GapFromProcfs,
	"unknown":       ledger.GapProcessUnknown,
	"errorFilename": ledger.GapReadError,
	"errorArgs":     ledger.GapReadError,
	"errorCWD":      ledger.GapReadError,
}

// gapOrder is the order in which gaps are reported.
var gapOrder = []ledger.Gap{
	ledger.GapTruncated,
	ledger.GapParentMissing,
	ledger.GapFromProcfs,
	ledger.GapProcessUnknown,
	ledger.GapReadError,
}

// gaps converts the space-separated process flags into gaps. Each gap appears
// once, in the order of the Gap constants; unrelated flags are ignored.
func gaps(flags string) []ledger.Gap {
	seen := map[ledger.Gap]bool{}
	for _, f := range strings.Fields(flags) {
		if g, ok := gapFlags[f]; ok {
			seen[g] = true
		}
	}
	var out []ledger.Gap
	for _, g := range gapOrder {
		if seen[g] {
			out = append(out, g)
		}
	}
	return out
}
