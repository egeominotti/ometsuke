// Package ledger defines the entries recorded by Ometsuke and how they are classified.
package ledger

import "slices"

// Kind names the type of event an entry records.
type Kind string

// Entry kinds.
const (
	KindExec       Kind = "exec"
	KindExit       Kind = "exit"
	KindKprobe     Kind = "kprobe"
	KindTracepoint Kind = "tracepoint"
	KindUprobe     Kind = "uprobe"
	KindLSM        Kind = "lsm"
	KindUSDT       Kind = "usdt"
	KindLoader     Kind = "loader"
)

var kinds = []Kind{KindExec, KindExit, KindKprobe, KindTracepoint, KindUprobe, KindLSM, KindUSDT, KindLoader}

// AllKinds returns every known kind.
func AllKinds() []Kind { return slices.Clone(kinds) }

// Valid reports whether k is one of the known kinds.
func (k Kind) Valid() bool { return slices.Contains(kinds, k) }

// Gap marks information that was missing when an entry was recorded.
type Gap string

// Known gaps.
const (
	GapTruncated      Gap = "truncated"
	GapParentMissing  Gap = "parent-missing"
	GapFromProcfs     Gap = "from-procfs"
	GapProcessUnknown Gap = "process-unknown"
	GapReadError      Gap = "read-error"
)

// AllGaps returns every known gap.
func AllGaps() []Gap {
	return []Gap{GapTruncated, GapParentMissing, GapFromProcfs, GapProcessUnknown, GapReadError}
}

// Action is the kernel-side action a policy applied to an event.
type Action string

// Kernel actions.
const (
	ActionNone     Action = ""
	ActionPost     Action = "post"
	ActionSigkill  Action = "sigkill"
	ActionSignal   Action = "signal"
	ActionOverride Action = "override"
	ActionNoPost   Action = "nopost"
)
