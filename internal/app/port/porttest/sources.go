package porttest

import (
	"context"
	"iter"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// source is a port.EventSource that yields es, then either waits for the
// context or yields err. Every source stops when the context ends or when the
// consumer stops iterating.
type source struct {
	es   []ledger.Entry
	hold bool
	err  error
}

// Source yields the entries, then ends.
func Source(es ...ledger.Entry) port.EventSource {
	return source{es: es}
}

// HoldingSource yields the entries, then waits until the context ends.
func HoldingSource(es ...ledger.Entry) port.EventSource {
	return source{es: es, hold: true}
}

// FailingSource yields the entries, then err.
func FailingSource(err error, es ...ledger.Entry) port.EventSource {
	return source{es: es, err: err}
}

func (s source) Events(ctx context.Context) iter.Seq2[ledger.Entry, error] {
	return func(yield func(ledger.Entry, error) bool) {
		for _, e := range s.es {
			if ctx.Err() != nil || !yield(e, nil) {
				return
			}
		}
		switch {
		case s.hold:
			<-ctx.Done()
		case s.err != nil:
			yield(ledger.Entry{}, s.err)
		}
	}
}
