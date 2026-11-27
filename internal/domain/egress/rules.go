package egress

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/netip"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const MaxRules = 128
const MaxEvidence = 1024
const MaxWindow = 24 * time.Hour

func observedPair(address string, port uint16) (netip.AddrPort, bool) {
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(ip.Unmap(), port), true
}

func Normalize(input []Rule) ([]Rule, error) {
	if len(input) == 0 || len(input) > MaxRules {
		return nil, errs.Invalid("Invalid allowlist size", "Save between 1 and 128 destination pairs.")
	}
	out := make([]Rule, 0, len(input))
	seen := map[netip.AddrPort]Rule{}
	for _, r := range input {
		ip, err := netip.ParseAddr(r.Address)
		if err != nil || ip.Zone() != "" || r.Port == 0 || (!ip.IsGlobalUnicast() && !ip.IsLoopback()) {
			return nil, errs.Invalid("Invalid TCP destination", "Use a literal, unambiguous unicast address and a nonzero port.")
		}
		p := netip.AddrPortFrom(ip.Unmap(), r.Port)
		r.Address = p.Addr().String()
		if r.ExpiresAt != nil {
			t := r.ExpiresAt.UTC()
			if t.IsZero() || !t.Equal(time.Unix(0, t.UnixNano())) {
				return nil, errs.Invalid("Invalid exception expiry", "Supply a UTC time inside the supported clock range.")
			}
			r.ExpiresAt = &t
		}
		if old, ok := seen[p]; ok {
			if (old.ExpiresAt == nil) != (r.ExpiresAt == nil) || (r.ExpiresAt != nil && !r.ExpiresAt.Equal(*old.ExpiresAt)) {
				return nil, errs.Invalid("Conflicting exception expiry", "Each destination pair has one expiry.")
			}
			continue
		}
		seen[p] = r
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Rule) int { return cmp.Or(cmp.Compare(a.Address, b.Address), cmp.Compare(a.Port, b.Port)) })
	return out, nil
}

// Revision identifies sorted normalized rules independently of the form revision.
func Revision(rules []Rule) string {
	if len(rules) == 0 {
		return ""
	}
	data, _ := json.Marshal(rules)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func Sum(a, b uint64) uint64 {
	if math.MaxUint64-a < b {
		return math.MaxUint64
	}
	return a + b
}

func Summarize(rules []Rule, attempts []Attempt, from, until time.Time) (Preview, []Destination) {
	p := Preview{From: from, Until: until, Insufficient: true}
	group := map[netip.AddrPort]*Destination{}
	policy := map[netip.AddrPort]*time.Time{}
	for _, r := range rules {
		k, _ := observedPair(r.Address, r.Port)
		policy[k] = r.ExpiresAt
	}
	for _, a := range attempts {
		if a.At.Before(from) || !a.At.Before(until) || a.Count == 0 {
			continue
		}
		p.Insufficient = false
		k, ok := observedPair(a.Address, a.Port)
		if !ok {
			p.Unknown = Sum(p.Unknown, a.Count)
			continue
		}
		a.Address = k.Addr().String()
		expiry, allowed := policy[k]
		switch {
		case len(rules) == 0 || a.Verdict == "unknown":
			p.Unknown = Sum(p.Unknown, a.Count)
		case allowed && (expiry == nil || a.At.Before(*expiry)):
			p.Allowed = Sum(p.Allowed, a.Count)
		default:
			p.Outside = Sum(p.Outside, a.Count)
		}
		d := group[k]
		if d == nil {
			d = &Destination{Address: a.Address, Port: a.Port, First: a.At, Last: a.At}
			group[k] = d
		}
		if a.At.Before(d.First) {
			d.First = a.At
		}
		if a.At.After(d.Last) {
			d.Last = a.At
		}
		d.Count = Sum(d.Count, a.Count)
		d.Attempts = append(d.Attempts, a)
	}
	out := make([]Destination, 0, len(group))
	for _, d := range group {
		slices.SortFunc(d.Attempts, func(a, b Attempt) int { return b.At.Compare(a.At) })
		out = append(out, *d)
	}
	slices.SortFunc(out, func(a, b Destination) int {
		return cmp.Or(b.Last.Compare(a.Last), cmp.Compare(a.Address, b.Address), cmp.Compare(a.Port, b.Port))
	})
	return p, out
}
