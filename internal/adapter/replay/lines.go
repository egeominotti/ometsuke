package replay

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
)

// maxLine is the longest recorded line, in bytes, without its line ending.
const maxLine = 1 << 20

// errLineTooLong reports a line over maxLine bytes; the line was read to its
// end and discarded.
var errLineTooLong = fmt.Errorf("line is longer than %d bytes", maxLine)

// lineReader reads a recording one line at a time, holding at most maxLine
// bytes of a line in memory.
type lineReader struct {
	br   *bufio.Reader
	line []byte
}

func newLineReader(src io.Reader) *lineReader {
	return &lineReader{br: bufio.NewReaderSize(src, 64<<10)}
}

// next returns the next line without its "\n" or "\r\n". The slice is valid
// until the following call. A line longer than maxLine gives errLineTooLong,
// and the end of the recording gives io.EOF.
func (l *lineReader) next() ([]byte, error) {
	l.line = l.line[:0]
	tooLong, read := false, false
	for {
		chunk, err := l.br.ReadSlice('\n')
		read = read || len(chunk) > 0
		// Keep room for the line ending, which is trimmed below.
		if !tooLong && len(l.line)+len(chunk) > maxLine+2 {
			tooLong, l.line = true, l.line[:0]
		}
		if !tooLong {
			l.line = append(l.line, chunk...)
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF) && !read:
			return nil, io.EOF
		case err != nil && !errors.Is(err, io.EOF):
			return nil, err
		}
		line := bytes.TrimSuffix(bytes.TrimSuffix(l.line, []byte("\n")), []byte("\r"))
		if tooLong || len(line) > maxLine {
			return nil, errLineTooLong
		}
		return line, nil
	}
}

// maxLineWarnings is how many skipped lines one pass warns about one by one;
// the rest are summed up in a single warning when the pass ends.
const maxLineWarnings = 10

// skipLog warns about the lines one pass skips without flooding the log.
type skipLog struct {
	log *slog.Logger
	n   int
}

// add records that line number line was skipped for err.
func (s *skipLog) add(line int, err error) {
	s.n++
	if s.n <= maxLineWarnings {
		s.log.Warn("replay: skipping line", "line", line, "error", err)
	}
}

// summarize warns once about the skipped lines add did not name.
func (s *skipLog) summarize() {
	if extra := s.n - maxLineWarnings; extra > 0 {
		s.log.Warn("replay: skipped more lines without naming them", "lines", extra)
	}
}
