package replay

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestLineReaderBoundaries(t *testing.T) {
	atLimit, overLimit := strings.Repeat("a", maxLine), strings.Repeat("b", maxLine+1)
	src := atLimit + "\r\n" + overLimit + "\n\nlast"
	l := newLineReader(strings.NewReader(src))
	for i, want := range []struct {
		line string
		err  error
	}{
		{atLimit, nil},
		{"", errLineTooLong},
		{"", nil},
		{"last", nil},
		{"", io.EOF},
		{"", io.EOF},
	} {
		got, err := l.next()
		if string(got) != want.line || !errors.Is(err, want.err) {
			t.Fatalf("line %d = %d bytes, %v; want %d bytes, %v", i+1, len(got), err, len(want.line), want.err)
		}
	}
}
