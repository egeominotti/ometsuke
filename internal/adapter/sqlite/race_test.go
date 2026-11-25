//go:build race

package sqlite

// The race detector slows everything about tenfold: the long WAL test
// ingests less, and its time budget is not checked.
const (
	raceEnabled = true
	walEntries  = 60_000
)
