package ingest

import "errors"

// The kinds of error Run returns, for whoever runs it to tell them apart
// with errors.Is: the source failed, or the store did. Each still matches
// the error it wraps.
var (
	// ErrSource marks a failure of the event source: a stream that broke,
	// or one the source refused.
	ErrSource = errors.New("ingest: the event source failed")
	// ErrStore marks a failure of the store: the batch was not kept.
	ErrStore = errors.New("ingest: the store failed")
)

// kindError is err, read as text, that also matches kind.
type kindError struct {
	kind error
	msg  string
	err  error
}

func (e *kindError) Error() string        { return e.msg + ": " + e.err.Error() }
func (e *kindError) Unwrap() error        { return e.err }
func (e *kindError) Is(target error) bool { return target == e.kind }

func sourceFailed(err error) error {
	return &kindError{kind: ErrSource, msg: "ingest: read events", err: err}
}

func storeFailed(err error) error {
	return &kindError{kind: ErrStore, msg: "ingest: store batch", err: err}
}
