package policies

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

var numbers = [...]string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}

func number(n int) string {
	if n < len(numbers) {
		return numbers[n]
	}
	return words.Count(uint64(n))
}
func initial(s string, change func(rune) rune) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(change(r)) + s[size:]
}
func quantity(n uint64, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return words.Count(n) + " " + many
}
func summary(rows []Row) words.Sentence {
	if len(rows) == 0 {
		return words.Sentence{words.Text("No policy is known to this host.")}
	}
	intro := initial(number(len(rows)), unicode.ToUpper) + " policies are known to this host. "
	if len(rows) == 1 {
		intro = "One policy is known to this host. "
	}
	out := words.Sentence{words.Text(intro)}
	count := map[string]int{}
	for _, r := range rows {
		count[r.Standing]++
	}
	type clause struct{ k, s, p string }
	groups := []clause{{"enforcing", "enforces", "enforce"}, {"watching", "watches", "watch"}, {"partly attached", "is only partly attached", "are only partly attached"}, {"not loaded", "failed to load", "failed to load"}, {"unproven", "has never been loaded", "have never been loaded"}}
	var rest []string
	for k := range count {
		if !slices.ContainsFunc(groups, func(g clause) bool { return g.k == k }) {
			rest = append(rest, k)
		}
	}
	slices.Sort(rest)
	for _, k := range rest {
		groups = append(groups, clause{k, "is " + k, "are " + k})
	}
	var parts words.Sentence
	for _, g := range groups {
		n := count[g.k]
		if n == 0 {
			continue
		}
		verb := g.p
		if n == 1 {
			verb = g.s
		}
		text := number(n) + " " + verb
		if len(parts) == 0 {
			text = initial(text, unicode.ToUpper)
		}
		if g.k == "enforcing" {
			parts = append(parts, words.Strong(text))
		} else {
			parts = append(parts, words.Text(text))
		}
	}
	for i, part := range parts {
		switch {
		case i == 0:
		case i == len(parts)-1 && len(parts) == 2:
			out = append(out, words.Text(" and "))
		case i == len(parts)-1:
			out = append(out, words.Text(", and "))
		default:
			out = append(out, words.Text(", "))
		}
		out = append(out, part)
	}
	return append(out, words.Text("."))
}

func policyPath(name string) string { return "/policies/" + url.PathEscape(name) }
func memory(b uint64) string {
	switch {
	case b == 0:
		return "0"
	case b < 1_000_000:
		return fmt.Sprintf("%.0f kB", float64(b)/1000)
	default:
		return fmt.Sprintf("%.1f MB", float64(b)/1_000_000)
	}
}
func hookCounts(p policy.Policy) (attached, total int) {
	if p.Status != nil {
		for _, h := range p.Status.Hooks {
			if h.State == policy.HookLoaded {
				attached++
			}
		}
		total = len(p.Status.Hooks)
	}
	if total == 0 && p.Copy != nil {
		total = len(p.Copy.Spec.Hooks)
	}
	return attached, total
}
func hookWords(p policy.Policy) (string, string, string) {
	k, n := hookCounts(p)
	line := fmt.Sprintf("%d of %d", k, n)
	if p.Standing() == "unproven" {
		return "not loaded yet", "never ran on a kernel", words.Warning
	}
	if p.Status == nil {
		return line, "not loaded", words.Danger
	}
	if p.Standing() == "not loaded" {
		msg := []rune(p.Status.Error)
		return line, "load failed: " + string(msg[:min(120, len(msg))]), words.Danger
	}
	for _, h := range p.Status.Hooks {
		switch h.State {
		case policy.HookNotFound, policy.HookPartlyNotFound:
			return line, h.Description + " is not in this kernel", words.Warning
		case policy.HookLoaded:
		default:
			return line, h.Description + " is not attached", words.Warning
		}
	}
	if n == 0 {
		return line, "no hooks reported", words.Warning
	}
	if len(p.Status.Hooks) == 1 {
		return line, p.Status.Hooks[0].Description, words.Success
	}
	if k != n {
		return line, "hooks missing", words.Warning
	}
	return line, "all attached", words.Success
}
func did(p policy.Policy) string {
	if p.Standing() == "not loaded" {
		return "Nothing, it never ran"
	}
	if p.Status == nil {
		return "Nothing yet"
	}
	c := p.Status.Counters
	enforcing := p.Status.Mode == policy.Enforce
	var acts []string
	if enforcing {
		if c.Signal > 0 {
			acts = append(acts, "killed "+quantity(c.Signal, "process", "processes"))
		}
		if c.Override > 0 {
			acts = append(acts, "refused "+quantity(c.Override, "operation", "operations"))
		}
		if len(acts) > 0 {
			return initial(strings.Join(acts, " and "), unicode.ToUpper)
		}
		if n := c.Acted(); n > 0 {
			return "Acted " + quantity(n, "time", "times")
		}
		return "Nothing yet"
	}
	if c.MonitorSignal > 0 {
		acts = append(acts, "killed "+words.Count(c.MonitorSignal))
	}
	if c.MonitorOverride > 0 {
		acts = append(acts, "refused "+words.Count(c.MonitorOverride))
	}
	if len(acts) > 0 {
		return "Would have " + strings.Join(acts, ", ")
	}
	if n := c.HeldBack(); n > 0 {
		return "Would have acted " + quantity(n, "time", "times")
	}
	if c.Post > 0 {
		return quantity(c.Post, "entry", "entries") + ", no actions"
	}
	return "Nothing yet"
}

func rowOf(p policy.Policy) Row {
	r := Row{Name: p.Name, Standing: string(p.Standing()), Did: did(p), Next: Target{"Open", policyPath(p.Name)}}
	if p.Copy != nil && (p.Status == nil || p.SameLoad()) {
		r.What = p.Copy.Spec.Description
		if r.What == "" {
			r.What = policy.Describe(p.Copy.Spec)
		}
	} else {
		r.What = "Loaded outside Ometsuke; its text is not kept here"
	}
	r.Hooks, r.HookNote, r.HookTone = hookWords(p)
	var b uint64
	if p.Status != nil {
		b = p.Status.MemoryBytes
	}
	r.Memory = memory(b)
	switch r.Standing {
	case "unproven":
		r.Next = Target{"Load it in watch mode", "/policies/load?name=" + url.QueryEscape(p.Name)}
	case "not loaded":
		r.Next.Label = "Read the error"
	case "partly attached":
		r.Next.Label = "See what is not covered"
	case "enforcing":
		if p.SameLoad() {
			r.Next = Target{"Return it to watching", policyPath(p.Name) + "/watch"}
		}
	case "watching":
		if ok, _ := p.CanEnforce(); ok {
			r.Next = Target{"Review it for enforce", policyPath(p.Name) + "/enforce"}
		}
	}
	return r
}
