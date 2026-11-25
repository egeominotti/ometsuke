package tetragonmap

import (
	"slices"
	"strings"

	"github.com/cilium/tetragon/api/v1/tetragon"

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
	for f := range strings.FieldsSeq(flags) {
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

// replacesParent reports an exec that replaced the image of its own process
// rather than starting a new one. Tetragon marks an exec that followed a
// clone with the flag "clone"; without it, and when the parent the event
// names is the same pid, that parent is the image the exec replaced
// (pkg/process/process.go AddExecEvent at v1.8.0). A procFS record, which
// has no "execve" flag, or a parent in another pid (the execve_map miss
// fallback) is not a replacement.
func replacesParent(p, parent *tetragon.Process) bool {
	flags := strings.Fields(p.GetFlags())
	return slices.Contains(flags, "execve") && !slices.Contains(flags, "clone") &&
		parent.GetExecId() != "" && parent.GetExecId() != p.GetExecId() &&
		parent.GetPid() != nil && parent.GetPid().GetValue() == p.GetPid().GetValue()
}
