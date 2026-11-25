// Package health holds what Ometsuke knows about the Tetragon agent it reads
// and about the stream of events the agent serves.
package health

import (
	"fmt"
	"path"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Probe is one kernel feature the agent probed when it started.
type Probe struct {
	Name    string
	Enabled *bool // nil when Tetragon did not say
}

// AgentInfo is what the agent says about itself.
type AgentInfo struct {
	Version string            // as GetVersion sends it
	Running bool              // GetHealth says HEALTH_STATUS_RUNNING
	Detail  string            // GetHealth's details when it is not running
	Probes  []Probe           // in Tetragon's order
	Conf    map[string]string // GetInfo.conf, each value printed; a value that cannot be decoded is left out
}

// Stream counts what one connection's event streams carried since the
// connection opened: every event received, and those that are not entries.
type Stream struct {
	Received    uint64 // every event, entries included
	RateLimited uint64 // process events Tetragon dropped, as its rate_limit_info events add them up
	Throttled   uint64 // process_throttle events
	// Skipped counts events of a type the ledger does not record by design
	// (not a process event, a rate limit or a throttle). They are not lost.
	Skipped uint64
	// Refused counts process events the ledger could not map into an entry:
	// they are lost at the ledger.
	Refused uint64
}

// SocketPath returns the path of the agent's address, which must be
// "unix://" followed by an absolute path other than the root. Tetragon's
// gRPC API has no authentication, so it is never reached over a network.
// The path may not hold a NUL, nor '#', '?' or '%', which gRPC would read
// as the fragment, the query or an escape of a URL. Any other address is an
// errs.ErrInvalid.
func SocketPath(addr string) (string, error) {
	p, ok := strings.CutPrefix(addr, "unix://")
	if !ok || len(p) < 2 || !path.IsAbs(p) || strings.ContainsAny(p, "\x00#?%") {
		return "", fmt.Errorf("the agent's address must be unix:// followed by an absolute path, such as unix:///var/run/tetragon/tetragon.sock: %w", errs.ErrInvalid)
	}
	return p, nil
}
