// Package disclosure decides what may leave the host about a set of ledger
// entries. Event text is redacted, cut to a size, numbered and fenced as data.
package disclosure

import (
	"regexp"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
)

// Redacted replaces a secret in the disclosed text.
const Redacted = "[redacted]"

const secretWord = `(?:password|passwd|passphrase|storepass|mysql_pwd|secret|token|api[_-]?key|access[_-]key|private[_-]key|credential|auth)`
const secretName = `(?i:[A-Za-z0-9_.-]*` + secretWord + `[A-Za-z0-9_.-]*)`

var (
	credentialHint = regexp.MustCompile(`(?i)(?:` + secretWord + `|cookie|curl|mysql|mariadb|openssl|sshpass|redis-cli|-pass)`)
	privateKey     = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----|$)`)
	keyShape       = regexp.MustCompile(`\b(?:(?:AKIA|ASIA)[0-9A-Z]{16}\b|gh[pousr]_[A-Za-z0-9]{36,}|xox[baprs]-[A-Za-z0-9-]+|sk-[A-Za-z0-9_-]{20,}|ts_[A-Za-z0-9]{16,}|eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+)`)
	messageID      = regexp.MustCompile(`<([^<>@\s]+)@[^<>@\s]+>`)
	userInfo       = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^/\s:@]*:([^\s]+)@`)
	assignment     = regexp.MustCompile(`(` + secretName + `)[ \t]*[:=][ \t]*`)
	onlyName       = regexp.MustCompile(`^` + secretName + `$`)
	jsonName       = regexp.MustCompile(`(?:\\?"` + secretName + `\\?"|'` + secretName + `')[ \t]*:[ \t]*`)
)

// Redact removes recognizable credentials and local alert Message-IDs from
// text prepared for disclosure. This is best-effort screening.
func Redact(text string) (string, int) {
	var total int
	for _, step := range []func(string) (string, int){
		func(s string) (string, int) { return replaceMatches(s, privateKey, 0) },
		redactJSON,
		func(s string) (string, int) { return redactCommand(s, false) },
		func(s string) (string, int) { return replaceMatches(s, userInfo, 1) },
		func(s string) (string, int) { return replaceMatches(s, keyShape, 0) },
		RedactAlertMessageIDs,
	} {
		var n int
		text, n = step(text)
		total += n
	}
	return text, total
}

// RedactAlertMessageIDs screens copied receipts using the sender's canonical
// format, including receipts whose alerts have left the recent history.
func RedactAlertMessageIDs(text string) (string, int) {
	e := edits{source: text}
	for _, m := range messageID.FindAllStringSubmatchIndex(text, -1) {
		n := alert.Notification{ID: text[m[2]:m[3]]}
		if alert.ValidID(n.ID) && n.EmailMessageID() == text[m[0]:m[1]] {
			e.replace(m[0], m[1])
		}
	}
	return e.result()
}

// edits writes nonoverlapping replacements in source order. A second pass
// over the same evidence keeps its existing markers.
type edits struct {
	source     string
	out        strings.Builder
	end, count int
}

func (e *edits) replace(start, end int) {
	if start >= end || e.source[start:end] == Redacted {
		return
	}
	e.change(start, end, Redacted, 1)
}

func (e *edits) change(start, end int, value string, count int) {
	if count == 0 {
		return
	}
	e.out.WriteString(e.source[e.end:start])
	e.out.WriteString(value)
	e.end = end
	e.count += count
}

func (e *edits) result() (string, int) {
	if e.count == 0 {
		return e.source, 0
	}
	e.out.WriteString(e.source[e.end:])
	return e.out.String(), e.count
}

func replaceMatches(text string, re *regexp.Regexp, group int) (string, int) {
	e := edits{source: text}
	for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
		e.replace(m[2*group], m[2*group+1])
	}
	return e.result()
}

func secretValue(name string) bool {
	n := strings.ReplaceAll(strings.ToLower(name), "_", "-")
	for _, suffix := range []string{"-file", "-path", "-stdin", "-env"} {
		if strings.HasSuffix(n, suffix) {
			return false
		}
	}
	return true
}

func redactJSON(text string) (string, int) {
	e := edits{source: text}
	for pos := 0; pos < len(text); {
		m := jsonName.FindStringIndex(text[pos:])
		if m == nil {
			break
		}
		start := pos + m[1]
		pos = start
		if start == len(text) {
			break
		}
		end := start
		switch c := text[start]; {
		case c == '"' || c == '\'':
			end = quotedEnd(text, start)
			if end > start+1 && text[end-1] == c {
				e.replace(start+1, end-1)
			} else {
				e.replace(start, end)
			}
		case strings.HasPrefix(text[start:], `\"`):
			// Escaped delimiters are ambiguous inside a shell argument. Cover
			// all following text if a closing delimiter cannot be identified.
			valueEnd, next := escapedStringEnd(text, start+2)
			e.replace(start+2, valueEnd)
			end = next
		case c == '[' || c == '{':
			depth := 0
			for end < len(text) {
				b := text[end]
				if b == '"' || b == '\'' {
					end = quotedEnd(text, end)
					continue
				}
				end++
				switch b {
				case '[', '{':
					depth++
				case ']', '}':
					depth--
				}
				if depth == 0 {
					break
				}
			}
			e.replace(start, end)
		default:
			for end < len(text) && !strings.ContainsRune(",}] \t\r\n", rune(text[end])) {
				end++
			}
			e.replace(start, end)
		}
		pos = end
	}
	return e.result()
}

// escapedStringEnd finds a JSON string delimiter inside another quoted
// string. Three backslashes before a quote encode an embedded quote. If
// the closing delimiter is missing, cover the entire remaining value.
func escapedStringEnd(text string, start int) (int, int) {
	for i := start; i < len(text); {
		if text[i] != '\\' {
			i++
			continue
		}
		begin := i
		for i < len(text) && text[i] == '\\' {
			i++
		}
		if i < len(text) && text[i] == '"' && (i-begin)%4 == 1 {
			return i - 1, i + 1
		}
	}
	return len(text), len(text)
}
