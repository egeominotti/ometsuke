package aiagent

import (
	"path"
	"strings"
)

func matchSignature(bin, args string) (signature, bool) {
	base := strings.ToLower(path.Base(bin))
	lowBin := strings.ToLower(bin)
	lowArgs := ""
	if args != "" {
		lowArgs = strings.ToLower(args)
	}
	for _, sig := range signatures {
		for _, tok := range sig.tokens {
			if base == tok || containsToken(lowBin, tok) || (lowArgs != "" && containsToken(lowArgs, tok)) {
				return sig, true
			}
		}
	}
	return signature{}, false
}

// containsToken matches tok on non-word boundaries so short tokens such as "tgi",
// "cursor", or "goose" never false-positive on substrings like "setgid",
// "postgis", "sql_cursor", or "mongoose".
func containsToken(text, tok string) bool {
	if tok == "" || len(tok) > len(text) {
		return false
	}
	for off := 0; off <= len(text)-len(tok); {
		idx := strings.Index(text[off:], tok)
		if idx < 0 {
			return false
		}
		start := off + idx
		end := start + len(tok)
		leftOK := start == 0 || !isTokenWord(text[start-1])
		rightOK := end == len(text) || !isTokenWord(text[end])
		if leftOK && rightOK {
			return true
		}
		off = start + 1
	}
	return false
}

func isTokenWord(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_'
}
