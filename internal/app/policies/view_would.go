package policies

import (
	"fmt"
	"time"
	"unicode"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

type observations struct {
	rows     []Match
	programs []Program
	node     string
}

// Names in the ledger only identify this load after the confirmed readback.
// An earlier instance's commands cannot substantiate this one's counters.
func matches(p policy.Policy, entries []ledger.Entry) observations {
	var e observations
	if !p.SameLoad() || p.Copy.LoadedAt.IsZero() {
		return e
	}
	since := p.Copy.LoadedAt
	if p.Status.Mode == policy.Enforce && p.Copy.Enforce != nil && p.Copy.Enforce.At.After(since) {
		since = p.Copy.Enforce.At
	}
	var bins []string
	counts := map[string]uint64{}
	for _, entry := range entries {
		if entry.Policy != p.Name || entry.At.Before(since) {
			continue
		}
		if e.node == "" {
			e.node = entry.Node
		}
		switch entry.Action {
		case ledger.ActionSigkill, ledger.ActionSignal, ledger.ActionOverride:
		default:
			continue
		}
		if p.Status.Mode != policy.Enforce && p.Status.Counters.HeldBack() == 0 {
			continue
		}
		binary := entry.Process.Binary
		command := binary
		if entry.Process.Args != "" {
			if binary == "" {
				command = entry.Process.Args
			} else {
				command = binary + " " + entry.Process.Args
			}
		}
		e.rows = append(e.rows, Match{At: entry.At, Command: command})
		if binary != "" {
			if counts[binary] == 0 {
				bins = append(bins, binary)
			}
			counts[binary]++
		}
		if len(e.rows) == 10 {
			break
		}
	}
	for _, b := range bins {
		e.programs = append(e.programs, Program{Command: b, Seen: "seen " + quantity(counts[b], "time", "times")})
	}
	return e
}

func duration(d time.Duration) string {
	switch {
	case d >= 24*time.Hour:
		return quantity(uint64(d/(24*time.Hour)), "day", "days")
	case d >= time.Hour:
		return quantity(uint64(d/time.Hour), "hour", "hours")
	case d >= time.Minute:
		return quantity(uint64(d/time.Minute), "minute", "minutes")
	default:
		return quantity(uint64(max(d, 0)/time.Second), "second", "seconds")
	}
}
func enforcePreview(p policy.Policy, e observations, now time.Time, operator string) EnforceView {
	ok, why := permission(p)
	v := EnforceView{Name: p.Name, CanEnforce: ok, CanWatch: p.SameLoad() && p.Status.Mode == policy.Enforce, WhyNot: why, SealedAs: operator}
	node := e.node
	if node == "" {
		node = "this host"
	}
	v.Effect = "The effect cannot be verified without its loaded text."
	if p.Copy != nil && (p.Status == nil || p.SameLoad()) {
		v.Effect = "From the moment you seal this, the kernel on " + node + " applies " + initial(policy.Describe(p.Copy.Spec), unicode.ToLower)
	}
	var c policy.Counters
	if p.Status != nil {
		c = p.Status.Counters
	}
	if ok {
		switch {
		case c.Post == 0 && c.HeldBack() == 0:
			v.Warning = &Warning{Title: "It has not matched anything while it watched. You would be enforcing a policy nobody has seen work."}
		case len(e.programs) > 0:
			v.Warning = &Warning{Title: quantity(uint64(len(e.programs)), "program", "programs") + " matched while it watched", Rows: e.programs, Advice: "If any of them is legitimate here, change the policy first: in enforce it will be stopped."}
		}
	}
	k, n := hookCounts(p)
	watched := "Not observed"
	if p.SameLoad() && !p.Copy.LoadedAt.IsZero() {
		watched = duration(now.Sub(p.Copy.LoadedAt))
	}
	v.Facts = []Fact{{"Watched for", fmt.Sprintf("%s, %d of %d hooks attached", watched, k, n)}, {"Would have acted", quantity(c.HeldBack(), "time", "times")}, {"To undo", "Return it to watching, at any time"}}
	return v
}
