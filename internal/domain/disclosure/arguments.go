package disclosure

import (
	"strings"
)

// argument retains both its rendered extent and the extent of its value.
// A surrounding pair of quotes belongs to the rendering; embedded quotes
// in a value do not change the extent that must be redacted.
type argument struct {
	start, end, lo, hi int
	incomplete         bool
}

func quotedEnd(s string, start int) int {
	for i := start + 1; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == s[start] {
			return i + 1
		}
	}
	return len(s)
}

func horizontal(b byte) bool { return b == ' ' || b == '\t' }
func separator(b byte, shell bool) bool {
	return horizontal(b) || b == '\n' || b == '\r' || b == '\v' || b == '\f' || shell && strings.IndexByte("();|&", b) >= 0
}

func nextArg(s string, pos int, shell bool) argument {
	for pos < len(s) && separator(s[pos], shell) {
		pos++
	}
	a := argument{start: pos, lo: pos}
	i := pos
	if pos < len(s) && (s[pos] == '"' || s[pos] == '\'') {
		// A rendered argument can itself contain quotes (a shell script or
		// Digest realm). Only a delimiter at an argument boundary can end it.
		for i = pos + 1; i < len(s); i++ {
			if s[i] == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if s[i] == s[pos] && i+1 < len(s) && strings.IndexByte(",}]:", s[i+1]) >= 0 && jsonContext(s, pos) {
				// A quoted key or scalar within a structured object.
				i++
				for i < len(s) && !separator(s[i], shell) {
					i++
				}
				a.hi, a.end = i, i
				return a
			}
			if s[i] == s[pos] && (i+1 == len(s) || separator(s[i+1], shell)) {
				a.lo, a.hi, a.end = pos+1, i, i+1
				return a
			}
		}
		a.lo, a.hi, a.end, a.incomplete = pos+1, i, i, true
		return a
	}
	for i < len(s) && !separator(s[i], shell) {
		c := s[i]
		if (c == '"' || c == '\'') && (shell || c == '"' || i > pos && s[i-1] == '=') {
			end := quotedEnd(s, i)
			if end == i+1 || s[end-1] != c {
				a.incomplete = true
			}
			i = end
			continue
		}
		if c == '\\' && i+1 < len(s) && (shell || s[i+1] == '"') {
			i++
		}
		i++
	}
	a.hi, a.end = i, i
	return a
}

func jsonContext(s string, pos int) bool {
	for pos > 0 && horizontal(s[pos-1]) {
		pos--
	}
	return pos > 0 && strings.IndexByte(",{[:", s[pos-1]) >= 0
}

func sameLineArg(s string, pos int, shell bool) argument {
	for pos < len(s) && horizontal(s[pos]) {
		pos++
	}
	if pos < len(s) && !separator(s[pos], shell) {
		return nextArg(s, pos, shell)
	}
	return argument{start: pos, end: pos, lo: pos, hi: pos}
}

func replaceValue(e *edits, lo, hi int) {
	if hi-lo >= 2 && (e.source[lo] == '"' || e.source[lo] == '\'') && e.source[hi-1] == e.source[lo] {
		lo++
		hi--
	}
	e.replace(lo, hi)
}

func argumentValue(e *edits, from int, shell bool) int {
	a := sameLineArg(e.source, from, shell)
	if a.start == a.end {
		return from
	}
	v := e.source[a.lo:a.hi]
	if strings.HasPrefix(v, "-") && onlyName.MatchString(v) && secretValue(v) {
		// The empty value is followed by another credential flag. Process
		// that flag and its own operand on the next iteration.
		return from
	}
	if v == "=" || v == ":" {
		return argumentValueAfterSeparator(e, a.end, shell)
	}
	if strings.HasPrefix(v, "=") {
		a.lo++
	}
	e.replace(a.lo, a.hi)
	return a.end
}

func argumentValueAfterSeparator(e *edits, from int, shell bool) int {
	a := sameLineArg(e.source, from, shell)
	e.replace(a.lo, a.hi)
	return a.end
}
