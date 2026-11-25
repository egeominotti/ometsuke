package port

import "github.com/egeominotti/ometsuke/internal/domain/disclosure"

// Screener looks for words addressed to a model in a text taken from an
// event, before the text reaches a judge or the model. It only flags: the
// text is sent all the same, fenced as data, and the flag goes with it.
// It is safe for concurrent use.
type Screener interface {
	Screen(text string) disclosure.Screening
}
