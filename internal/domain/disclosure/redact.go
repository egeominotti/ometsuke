// Package disclosure decides what may leave the host about a set of ledger
// entries: their text with what looks like a secret redacted, cut to a
// size, numbered, and fenced as data, so that neither a judge nor the
// language model ever receives a raw command line.
package disclosure

import (
	"regexp"
	"strings"
)

// Redacted is what replaces a secret's value.
const Redacted = "[redacted]"

// value is a secret's value: quoted, or up to a space or a quote.
const value = "(\"[^\"]*\"|'[^']*'|[^\\s\"'`]+)"

// secretName is a name that holds PASSWORD, PASSWD, SECRET, TOKEN, APIKEY,
// API_KEY, ACCESS_KEY, PRIVATE_KEY, CREDENTIAL or AUTH, in any case, with a
// hyphen accepted for the underscore. The words sit inside the pattern, so
// a name without them never matches and the search runs in linear time:
// in username=bob,password=x it finds password=x.
const secretName = `(?i:[A-Za-z0-9_.-]*(?:password|passwd|secret|token|api[_-]?key|access[_-]key|private[_-]key|credential|auth)[A-Za-z0-9_.-]*)`

// rule is one shape of secret: the matches of re, of which group (0 for the
// whole match) is the value replaced.
type rule struct {
	re    *regexp.Regexp
	group int
}

// rules are applied in order; a value an earlier rule replaced is not
// counted again.
var rules = []rule{
	// A PEM private key, to its end line or the end of the text.
	{re: regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY-----|$)`)},
	// NAME=value and NAME: value; a Bearer or Basic scheme is kept.
	{re: regexp.MustCompile(secretName + `(?:=|:[ \t]+)(?:(?i:bearer|basic)[ \t]+)?` + value), group: 1},
	// The argument of a secret flag, joined by = or a space.
	{re: regexp.MustCompile(`(?i)(?:^|[\s"'])--(?:password|passwd|token|secret|api-key|access-key|auth)(?:=|[ \t]+)` + value), group: 1},
	// What follows Bearer or Basic in an Authorization header.
	{re: regexp.MustCompile(`(?i)authorization:[ \t]*(?:bearer|basic)[ \t]+([^\s"'` + "`" + `]+)`), group: 1},
	// The password of a URL's user:password@.
	{re: regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^/\s:@]+:([^/\s@]+)@`), group: 1},
	// Shapes of keys that need no name.
	{re: regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{re: regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}`)},
	{re: regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]+`)},
	{re: regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{re: regexp.MustCompile(`\bts_[A-Za-z0-9]{16,}`)},
	{re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`)},
}

// Redact replaces what looks like a secret with "[redacted]" and says how
// many it replaced. It replaces the value, never the name: a PEM private
// key block; the value of NAME=value or NAME: value whose name holds
// PASSWORD, PASSWD, SECRET, TOKEN, APIKEY, API_KEY, ACCESS_KEY,
// PRIVATE_KEY, CREDENTIAL or AUTH in any case; the argument of --password,
// --passwd, --token, --secret, --api-key, --access-key or --auth; a Bearer
// or Basic credential; a URL's password; and the shapes of AWS, GitHub,
// Slack, sk- and ts_ keys and of a JWT. It does not catch every secret.
func Redact(text string) (string, int) {
	total := 0
	for _, r := range rules {
		var n int
		text, n = r.apply(text)
		total += n
	}
	return text, total
}

// apply replaces the value of each match of r in text.
func (r rule) apply(text string) (string, int) {
	matches := r.re.FindAllStringSubmatchIndex(text, -1)
	if matches == nil {
		return text, 0
	}
	var b strings.Builder
	last, n := 0, 0
	for _, m := range matches {
		start, end := m[2*r.group], m[2*r.group+1]
		if start < 0 {
			continue
		}
		v := text[start:end]
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			start, end = start+1, end-1 // keep the quotes
			v = text[start:end]
		}
		if v == "" || v == Redacted {
			continue
		}
		b.WriteString(text[last:start])
		b.WriteString(Redacted)
		last = end
		n++
	}
	b.WriteString(text[last:])
	return b.String(), n
}
