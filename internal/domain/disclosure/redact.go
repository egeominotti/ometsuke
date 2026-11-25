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

// value is a secret's value: a quoted string; an opening quote never
// closed, to the next space; or anything up to the next space, quotes
// included. A value that eats a closing quote redacts too much, which is
// the safe direction.
const value = `("[^"]*"|'[^']*'|["']\S*|[^\s"'` + "`" + `]\S*)`

// secretWord is one of PASSWORD, PASSWD, SECRET, TOKEN, APIKEY, API_KEY,
// ACCESS_KEY, PRIVATE_KEY, CREDENTIAL or AUTH, with a hyphen accepted for
// the underscore. secretName is a name that holds one, in any case. The
// words sit inside the pattern, so a name without them never matches and
// the search runs in linear time: in username=bob,password=x it finds
// password=x.
const (
	secretWord = `(?:password|passwd|secret|token|api[_-]?key|access[_-]key|private[_-]key|credential|auth)`
	secretName = `(?i:[A-Za-z0-9_.-]*` + secretWord + `[A-Za-z0-9_.-]*)`
)

// rule is one shape of secret.
type rule interface {
	apply(text string) (string, int)
}

// pattern is a rule written as a regular expression. Of the groups in
// values, the first that took part in a match is the value replaced (0 is
// the whole match). When skip refuses the text of the group name, the
// match is not a secret, and the search starts again at its value, which
// may hold one. A pattern with when applies only to a text when matches.
type pattern struct {
	re     *regexp.Regexp
	values []int
	name   int
	skip   func(name string) bool
	when   *regexp.Regexp
}

// rules are applied in order; a value an earlier rule replaced is not
// counted again.
var rules = []rule{
	// A PEM or PGP private key, to its end line or the end of the text.
	pattern{re: regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----|$)`)},
	// Authorization and Proxy-Authorization, with any scheme.
	authorization{},
	// "name": "value" in JSON, also with escaped quotes, and "name": 123.
	pattern{re: regexp.MustCompile(`\\?"` + secretName + `\\?"[ \t]*:[ \t]*(?:\\?"((?:[^"\\]|\\.)*)"?|([^\s,}\]"\\]+))`), values: []int{1, 2}},
	// NAME=value and NAME: value.
	pattern{re: regexp.MustCompile(`(` + secretName + `)(?:=|:[ \t]+)` + value), values: []int{2}, name: 1, skip: notASecretName},
	// NAME:value, a name that starts a word.
	pattern{re: regexp.MustCompile(`(?:^|[\s"'{,;(])(` + secretName + `):` + value), values: []int{2}, name: 1, skip: notASecretName},
	// The argument of a flag whose name holds a secret word, joined by =
	// or a space.
	pattern{re: regexp.MustCompile(`(?i)(?:^|[\s"'])(--[a-z0-9_-]*` + strings.ReplaceAll(secretWord, `[_-]?`, `-?`) + `[a-z0-9_-]*)(?:=|[ \t]+)` + value), values: []int{2}, name: 1, skip: notASecretName},
	// The password of a URL's user:password@, the user possibly empty.
	pattern{re: regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^/\s:@]*:([^/\s@]+)@`), values: []int{1}},
	// curl -u user:password and --user user:password.
	pattern{re: regexp.MustCompile(`(?:^|\s)(?:-u|--user)(?:=|[ \t]+)[^\s:]*:` + value), values: []int{1}, when: regexp.MustCompile(`(?:^|[\s/])curl(?:\s|$)`)},
	// openssl -pass, -passin, -passout pass:PASSWORD.
	pattern{re: regexp.MustCompile(`(?i)(?:^|\s)-pass(?:in|out)?[ \t]+pass:` + value), values: []int{1}},
	// mysql -pPASSWORD, the password glued to the flag.
	pattern{re: regexp.MustCompile(`(?:^|\s)-p(\S+)`), values: []int{1}, when: regexp.MustCompile(`(?:^|[\s/])(?:mysql|mariadb)[a-z-]*(?:\s|$)`)},
	// Shapes of keys that need no name.
	pattern{re: regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	pattern{re: regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}`)},
	pattern{re: regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]+`)},
	pattern{re: regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	pattern{re: regexp.MustCompile(`\bts_[A-Za-z0-9]{16,}`)},
	pattern{re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`)},
}

// notASecretName reports a name whose value is not a secret: one that
// names where a secret is (a -file, -path, -stdin or -env), and the
// Authorization headers, which authorization redacts.
func notASecretName(name string) bool {
	n := strings.ReplaceAll(strings.ToLower(name), "_", "-")
	for _, s := range []string{"-file", "-path", "-stdin", "-env", "authorization"} {
		if strings.HasSuffix(n, s) {
			return true
		}
	}
	return false
}

// Redact replaces what looks like a secret with "[redacted]" and says how
// many it replaced. It replaces the value, never the name: a PEM or PGP
// private key block; an Authorization header's credentials; the value of
// NAME=value, NAME: value, NAME:value or a JSON "NAME": value whose name
// holds PASSWORD, PASSWD, SECRET, TOKEN, APIKEY, API_KEY, ACCESS_KEY,
// PRIVATE_KEY, CREDENTIAL or AUTH in any case; the argument of a flag such
// as --password, --db-password or --auth-token; a URL's password; curl's
// -u user:password, mysql's -pPASSWORD and openssl's pass:PASSWORD; and the
// shapes of AWS, GitHub, Slack, sk- and ts_ keys and of a JWT. It does not
// catch every secret.
func Redact(text string) (string, int) {
	total := 0
	for _, r := range rules {
		var n int
		text, n = r.apply(text)
		total += n
	}
	return text, total
}

func (p pattern) apply(text string) (string, int) {
	if p.when != nil && !p.when.MatchString(text) {
		return text, 0
	}
	var b strings.Builder
	last, n := 0, 0
	for pos := 0; pos < len(text); {
		m := p.re.FindStringSubmatchIndex(text[pos:])
		if m == nil {
			break
		}
		for i := range m {
			if m[i] >= 0 {
				m[i] += pos
			}
		}
		start, end := m[0], m[1]
		for _, g := range p.values {
			if m[2*g] >= 0 {
				start, end = m[2*g], m[2*g+1]
				break
			}
		}
		if p.skip != nil && p.skip(text[m[2*p.name]:m[2*p.name+1]]) {
			pos = m[1]
			if start > m[0] {
				pos = start // the value, after a non-empty name: the search moves on
			}
			continue
		}
		pos = m[1]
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
	if n == 0 {
		return text, 0
	}
	b.WriteString(text[last:])
	return b.String(), n
}
