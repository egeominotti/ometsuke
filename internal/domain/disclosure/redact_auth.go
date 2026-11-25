package disclosure

import (
	"regexp"
	"strings"
)

// authHeader is the start of an Authorization or Proxy-Authorization
// header, written NAME: value or NAME=value.
var authHeader = regexp.MustCompile(`(?i)(?:proxy-)?authorization[ \t]*[:=][ \t]*`)

// schemes are the authentication schemes, in lower case, whose name is
// kept: those of the IANA registry and the common vendor ones.
var schemes = map[string]bool{
	"basic": true, "bearer": true, "digest": true, "hoba": true, "mutual": true, "negotiate": true,
	"ntlm": true, "oauth": true, "scram-sha-1": true, "scram-sha-256": true, "vapid": true,
	"aws4-hmac-sha256": true, "token": true, "apikey": true, "api-key": true, "ssws": true,
	"bot": true, "dpop": true, "gssapi": true, "privatetoken": true, "concealed": true,
	"hmac": true, "key": true, "sharedkey": true, "splunk": true,
}

// authorization redacts an Authorization header's credentials: what
// follows a known scheme, the words of a list joined by commas (Digest's
// username="u", realm="r", …) included. A first word that is not a known
// scheme may be the credential itself, so it is redacted together with
// the word after it.
type authorization struct{}

func (authorization) apply(text string) (string, int) {
	var b strings.Builder
	last, n := 0, 0
	for _, loc := range authHeader.FindAllStringIndex(text, -1) {
		if loc[0] < last {
			continue
		}
		start := loc[1]
		first := tokenEnd(text, start)
		if first == start {
			continue
		}
		end := first
		if next := nextToken(text, first); next >= 0 {
			if schemes[strings.ToLower(text[start:first])] {
				start = next
			}
			end = tokenEnd(text, next)
		} else if schemes[strings.ToLower(text[start:first])] {
			continue // a scheme alone carries no credential
		}
		for text[end-1] == ',' {
			next := nextToken(text, end)
			if next < 0 {
				break
			}
			end = tokenEnd(text, next)
		}
		if text[start:end] == Redacted {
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

// tokenEnd is the end of the run of characters other than white space
// that starts at i.
func tokenEnd(text string, i int) int {
	if j := strings.IndexAny(text[i:], " \t\r\n\v\f"); j >= 0 {
		return i + j
	}
	return len(text)
}

// nextToken is the start of the word after the spaces or tabs at i, or -1
// when the line ends first.
func nextToken(text string, i int) int {
	j := i
	for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
		j++
	}
	if j == i || j == len(text) || strings.ContainsRune("\r\n\v\f", rune(text[j])) {
		return -1
	}
	return j
}
