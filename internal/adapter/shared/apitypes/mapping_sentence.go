package apitypes

import "github.com/egeominotti/ometsuke/internal/app/words"

// FromSentence maps a sentence part by part; an empty one is [], never
// null. Each part carries only the fields of its kind.
func FromSentence(s words.Sentence) Sentence {
	out := make(Sentence, 0, len(s))
	for _, p := range s {
		out = append(out, fromPart(p))
	}
	return out
}

func fromPart(p words.Part) SentencePart {
	sp := SentencePart{Kind: SentencePartKind(p.Kind), Text: p.Text}
	switch p.Kind {
	case words.KindTone, words.KindAt:
		if p.Tone != "" {
			tone := Tone(p.Tone)
			sp.Tone = &tone
		}
		if p.Kind == words.KindAt {
			at := p.At.UTC()
			sp.At = &at
		}
	case words.KindLink:
		to, code := p.To, p.Code
		sp.To, sp.Code = &to, &code
	case words.KindRef:
		ref := p.Ref
		sp.Ref, sp.Text = &ref, ""
	}
	return sp
}
