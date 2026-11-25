//go:build !race

package sqlite

const (
	raceEnabled = false
	walEntries  = 300_000
)
