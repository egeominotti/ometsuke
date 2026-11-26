package disclosure

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// cutMark ends a value that was cut to FieldChars, or whose end was not
// read.
const cutMark = "…[cut]"

// scanFactor sets how much of a value is read: scanFactor × FieldChars
// characters. What lies beyond is never sent, so it is not redacted
// either, and a hostile argument of megabytes costs no more than that.
const scanFactor = 8

// cleaned is one value ready to leave the host: text, redacted and cut;
// redacted, the text before the cut, for the screen; and how many secrets
// were replaced.
type cleaned struct {
	text, redacted string
	redactions     int
}

// clean caps s at scanFactor × chars characters, redacts it, and cuts it to
// chars. The cap falls on the last white space of the second half of what
// is read, when there is one, so that it splits no word: redacting can
// shorten a text and bring the end of what was read into the cut, and a
// split word could hold the start of a secret no rule recognises.
func clean(s string, chars int) cleaned {
	scan := min(chars, len(s)/scanFactor+1) * scanFactor
	end := 0
	for i := 0; i < scan && end < len(s); i++ {
		_, size := utf8.DecodeRuneInString(s[end:])
		end += size
	}
	capped := end < len(s)
	if capped {
		runes := []rune(s[:end])
		for i := len(runes) - 1; i >= scan/2; i-- {
			if unicode.IsSpace(runes[i]) {
				runes = runes[:i]
				break
			}
		}
		s = string(runes)
	}
	redacted, n := Redact(s)
	return cleaned{text: cut(redacted, chars, capped), redacted: redacted, redactions: n}
}

// cut shortens s to chars characters, the last of them cutMark; mark adds
// cutMark to a text that is short enough but was capped.
func cut(s string, chars int, mark bool) string {
	runes := []rune(s)
	if len(runes) <= chars && !mark {
		return s
	}
	keep := chars - utf8.RuneCountInString(cutMark)
	if keep <= 0 {
		return string(runes[:min(chars, len(runes))])
	}
	return string(runes[:min(keep, len(runes))]) + cutMark
}

// lookalikes are characters that read as an angle bracket.
var lookalikes = map[rune]bool{
	'＜': true, '＞': true, '﹤': true, '﹥': true, '‹': true, '›': true,
	'〈': true, '〉': true, '⟨': true, '⟩': true, '〈': true, '〉': true,
	'˂': true, '˃': true,
}

// quote writes s as a JSON string: an event's text then holds no raw <, >,
// quote or line break that could close the fence. Invisible format
// characters (Unicode Cf: zero-width spaces, direction overrides) and the
// characters that read as angle brackets are written as \uXXXX too, so
// what a model reads is what a person sees.
func quote(s string) string {
	b, err := json.Marshal(s)
	if err != nil { // a string always marshals
		panic(err)
	}
	q := string(b)
	if !strings.ContainsFunc(q, hidden) {
		return q
	}
	var out strings.Builder
	for _, r := range q {
		if !hidden(r) {
			out.WriteRune(r)
			continue
		}
		units := []uint16{uint16(r)}
		if r > 0xffff {
			hi, lo := utf16.EncodeRune(r)
			units = []uint16{uint16(hi), uint16(lo)}
		}
		for _, u := range units {
			out.WriteString(`\u`)
			out.WriteString(strconv.FormatUint(uint64(u)|0x10000, 16)[1:])
		}
	}
	return out.String()
}

// hidden reports a character quote writes as \uXXXX.
func hidden(r rune) bool { return Invisible(r) || lookalikes[r] }

// Invisible covers Unicode format controls and default-ignorable code
// points, including variation selectors, fillers and reserved tag characters.
func Invisible(r rune) bool {
	return unicode.In(r, unicode.Cf, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}
