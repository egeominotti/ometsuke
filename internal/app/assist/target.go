package assist

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

var fileWords = regexp.MustCompile(`(?i)\b(file|files|file-open|reads?|writes?|filesystem|lettur[ae]|scrittur[ae])\b`)
var networkWords = regexp.MustCompile(`(?i)\b(network|networking|tcp|connections?|connects?|sockets?|outbound|rete|connession[ei])\b`)

func requestedActivity(question string) (string, error) {
	files, network := fileWords.MatchString(question), networkWords.MatchString(question)
	switch {
	case files && network:
		return "", errs.Invalid("Choose one monitoring activity", "Ask about file opens or TCP connections.")
	case files:
		return "files", nil
	case network:
		return "connections", nil
	default:
		return "", nil
	}
}

// Replace only whole paths found in the bounded local sample. Using the
// longest match handles spaces and paths that share a directory or prefix.
func localTarget(question string, keys []watchKey) (string, string, error) {
	var target string
	var result strings.Builder
	for {
		at := strings.IndexByte(question, '/')
		if at < 0 {
			result.WriteString(question)
			break
		}
		before, _ := utf8.DecodeLastRuneInString(question[:at])
		var best string
		if at == 0 || unicode.IsSpace(before) || strings.ContainsRune("('\"[{=\x60", before) {
			for _, k := range keys {
				if len(k.path) <= len(best) || !strings.HasPrefix(question[at:], k.path) {
					continue
				}
				tail := question[at+len(k.path):]
				if pathEnds(tail, before) {
					best = k.path
				}
			}
		}
		if best == "" {
			return "", "", errs.Conflict("The requested path was not observed", "Choose an exact path from recent executable observations or supported kernel probe entries.")
		}
		if target != "" && target != best {
			return "", "", errs.Invalid("Choose one local path", "Request one exact watch target at a time.")
		}
		target = best
		result.WriteString(question[:at])
		result.WriteString("watch candidate 1")
		question = question[at+len(best):]
	}
	screened := result.String()
	if strings.ContainsRune(screened, '\\') {
		return "", "", errs.Invalid("Keep paths on this host", "Choose one exact Linux path from the recorded activity.")
	}
	return target, screened, nil
}

func pathEnds(tail string, before rune) bool {
	if before == '\'' || before == '"' || before == 0x60 {
		return strings.HasPrefix(tail, string(before))
	}
	if tail == "" {
		return true
	}
	first, n := utf8.DecodeRuneInString(tail)
	if unicode.IsSpace(first) || strings.ContainsRune("')\"]}\x60", first) {
		return true
	}
	if strings.ContainsRune(".,?!;:", first) {
		next, _ := utf8.DecodeRuneInString(tail[n:])
		return len(tail) == n || unicode.IsSpace(next)
	}
	return false
}
