// Package replaytest builds large recordings for benchmarks out of a real
// one, so the benchmarks run on the shape of real Tetragon events.
package replaytest

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// LabRecording is the real recording the synthetic ones are built from,
// relative to the repository root.
const LabRecording = "testdata/recordings/lab-docker-exec.jsonl"

// holes are the values one round of a synthetic recording changes: exec IDs
// (submatch 1), pids and tids (submatch 2) and RFC 3339 times (submatch 3).
var holes = regexp.MustCompile(`"(?:parent_)?exec_id":"([^"]*)"|"(?:pid|tid)":(\d+)|"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?Z)"`)

// hole is one value of a source line that each round rewrites.
type hole struct {
	start, end int // the value's bytes in the line
	execID     []byte
	pid        uint64
	at         time.Time
	kind       byte // 'e', 'p' or 't'
}

type template struct {
	line  []byte
	holes []hole
}

// Within is how much time a synthetic recording spans at most: inside the
// API's longest density window, so a density query can count all of it.
const Within = 12 * time.Hour

// Synthesize writes n lines built from src, a recording of one event per
// line. Round k repeats src's lines in order with every exec ID made unique
// to the round, every pid and tid raised by k*100000 and every time moved k
// spans of the recording later, so the rounds read as distinct processes in
// time order, as a long recording would. When the rounds would last longer
// than Within, the times are compressed to fit, keeping their order.
func Synthesize(w io.Writer, src []byte, n int) error {
	ts, first, last, err := templates(src)
	if err != nil {
		return err
	}
	span := last.Sub(first) + time.Second
	rounds := (n + len(ts) - 1) / len(ts)
	clock := clock{first: first, span: span, scale: min(1, float64(Within)/(float64(span)*float64(rounds)))}
	bw := bufio.NewWriterSize(w, 1<<20)
	var buf []byte
	for i := range n {
		k := i / len(ts)
		t := ts[i%len(ts)]
		buf = buf[:0]
		prev := 0
		for _, h := range t.holes {
			buf = append(buf, t.line[prev:h.start]...)
			buf = h.rewrite(buf, k, clock)
			prev = h.end
		}
		buf = append(buf, t.line[prev:]...)
		buf = append(buf, '\n')
		if _, err := bw.Write(buf); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// clock moves a recorded time into round k.
type clock struct {
	first time.Time
	span  time.Duration
	scale float64
}

func (c clock) at(t time.Time, k int) time.Time {
	offset := time.Duration(k)*c.span + t.Sub(c.first)
	return c.first.Add(time.Duration(float64(offset) * c.scale))
}

func (h hole) rewrite(buf []byte, k int, c clock) []byte {
	switch h.kind {
	case 'e':
		if k == 0 {
			return append(buf, h.execID...)
		}
		raw := fmt.Appendf(nil, "%s:r%d", h.execID, k)
		if dec, err := base64.StdEncoding.DecodeString(string(h.execID)); err == nil {
			raw = fmt.Appendf(nil, "%s:r%d", dec, k)
		}
		return base64.StdEncoding.AppendEncode(buf, raw)
	case 'p':
		return strconv.AppendUint(buf, h.pid+uint64(k)*100000, 10)
	default:
		return c.at(h.at, k).UTC().AppendFormat(buf, time.RFC3339Nano)
	}
}

// templates finds the holes of every non-empty line of src, and the first
// and last time any line carries.
func templates(src []byte) (ts []template, first, last time.Time, err error) {
	for line := range bytes.Lines(src) {
		line = bytes.TrimRight(line, "\r\n")
		if len(line) == 0 {
			continue
		}
		t := template{line: line}
		for _, m := range holes.FindAllSubmatchIndex(line, -1) {
			h, err := newHole(line, m)
			if err != nil {
				return nil, first, last, err
			}
			if h.kind == 't' {
				if first.IsZero() || h.at.Before(first) {
					first = h.at
				}
				if h.at.After(last) {
					last = h.at
				}
			}
			t.holes = append(t.holes, h)
		}
		ts = append(ts, t)
	}
	if len(ts) == 0 {
		return nil, first, last, fmt.Errorf("synthesize: the source recording is empty")
	}
	return ts, first, last, nil
}

func newHole(line []byte, m []int) (hole, error) {
	switch {
	case m[2] >= 0:
		return hole{start: m[2], end: m[3], kind: 'e', execID: line[m[2]:m[3]]}, nil
	case m[4] >= 0:
		pid, err := strconv.ParseUint(string(line[m[4]:m[5]]), 10, 32)
		return hole{start: m[4], end: m[5], kind: 'p', pid: pid}, err
	default:
		// The quotes stay outside the hole, so only the time is rewritten.
		at, err := time.Parse(time.RFC3339Nano, string(line[m[6]:m[7]]))
		return hole{start: m[6], end: m[7], kind: 't', at: at}, err
	}
}

// RepoFile returns the path of a file given relative to the repository
// root, found from the test's working directory.
func RepoFile(tb testing.TB, rel string) string {
	tb.Helper()
	dir, err := os.Getwd()
	if err != nil {
		tb.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, rel)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			tb.Fatal("no go.mod in any parent directory")
		}
		dir = parent
	}
}

// WriteSynthetic writes a recording of n lines built from the lab recording
// into dir and returns its path, with the lab recording's container sidecar
// beside it.
func WriteSynthetic(tb testing.TB, dir string, n int) string {
	tb.Helper()
	lab := RepoFile(tb, LabRecording)
	src, err := os.ReadFile(lab)
	if err != nil {
		tb.Fatal(err)
	}
	path := filepath.Join(dir, fmt.Sprintf("synthetic-%d.jsonl", n))
	f, err := os.Create(path)
	if err != nil {
		tb.Fatal(err)
	}
	if err := Synthesize(f, src, n); err != nil {
		f.Close()
		tb.Fatal(err)
	}
	if err := f.Close(); err != nil {
		tb.Fatal(err)
	}
	sidecar, err := os.ReadFile(lab + ".containers.json")
	if err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(path+".containers.json", sidecar, 0o600); err != nil {
		tb.Fatal(err)
	}
	return path
}
