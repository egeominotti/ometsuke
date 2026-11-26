package disclosure

import (
	"regexp"
	"strings"
)

// authHeader is the start of an Authorization or Proxy-Authorization
// header, written NAME: value or NAME=value.
var authHeader = regexp.MustCompile(`(?i)(?:(?:proxy-)?authorization|cookie)[ \t]*[:=][ \t]*`)

// schemes are the authentication schemes, in lower case, whose name is
// kept: those of the IANA registry and the common vendor ones.
var schemes = map[string]bool{
	"basic": true, "bearer": true, "digest": true, "hoba": true, "mutual": true, "negotiate": true,
	"ntlm": true, "oauth": true, "scram-sha-1": true, "scram-sha-256": true, "vapid": true,
	"aws4-hmac-sha256": true, "token": true, "apikey": true, "api-key": true, "ssws": true,
	"bot": true, "dpop": true, "gssapi": true, "privatetoken": true, "concealed": true,
	"hmac": true, "key": true, "sharedkey": true, "splunk": true,
}

// redactHeader covers a whole quoted argument or, without a rendering
// delimiter around the header, the rest of its line. A known authorization
// scheme is safe to retain, even for Digest's multi-part credentials.
func redactHeader(e *edits, a argument) (int, bool) {
	v := e.source[a.lo:a.hi]
	m := authHeader.FindStringIndex(v)
	if m == nil {
		return a.end, false
	}
	end := a.hi
	if a.start == a.lo {
		end = len(e.source)
		if i := strings.IndexAny(e.source[a.lo:], "\r\n"); i >= 0 {
			end = a.lo + i
		}
	}
	start := a.lo + m[1]
	for start < end && horizontal(e.source[start]) {
		start++
	}
	if start > end {
		return a.end, false
	}
	cookie := strings.HasPrefix(strings.ToLower(v[m[0]:]), "cookie")
	if !cookie {
		rest := e.source[start:end]
		i := strings.IndexAny(rest, " \t")
		if i > 0 && schemes[strings.ToLower(rest[:i])] {
			start += i
			for start < end && horizontal(e.source[start]) {
				start++
			}
		} else if schemes[strings.ToLower(rest)] {
			start = end
		}
	}
	// A credential assignment may itself contain header-shaped text.
	// Cover its value from the start, including all header parameters.
	if offset, ok := assignmentValue(v[:m[0]]); ok {
		start = a.lo + offset
	}
	e.replace(start, end)
	return max(a.end, end), true
}
