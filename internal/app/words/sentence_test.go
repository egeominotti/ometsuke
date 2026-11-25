package words_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/words"
)

func TestCountHasThousandsSeparators(t *testing.T) {
	for n, want := range map[uint64]string{0: "0", 7: "7", 999: "999", 1000: "1,000", 6180: "6,180", 65536: "65,536", 1234567: "1,234,567"} {
		if got := words.Count(n); got != want {
			t.Errorf("Count(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestPartsSetOnlyTheirFields(t *testing.T) {
	at := time.Date(2026, 11, 25, 13, 41, 0, 0, time.UTC)
	got := words.Sentence{
		words.Text("a"), words.Strong("b"), words.Code("c"), words.Toned(words.Warning, "d"),
		words.At(at, "lost at {at}", words.Warning), words.Link("e", "/health", true), words.Ref(3),
	}
	want := words.Sentence{
		{Kind: words.KindText, Text: "a"},
		{Kind: words.KindStrong, Text: "b"},
		{Kind: words.KindCode, Text: "c"},
		{Kind: words.KindTone, Text: "d", Tone: words.Warning},
		{Kind: words.KindAt, Text: "lost at {at}", Tone: words.Warning, At: at},
		{Kind: words.KindLink, Text: "e", To: "/health", Code: true},
		{Kind: words.KindRef, Ref: 3},
	}
	if len(got) != len(want) {
		t.Fatalf("len = %d", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("part %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestPlainJoinsTheWords(t *testing.T) {
	s := words.Sentence{words.Text("Tetragon is connected. "), words.At(time.Time{}, "3 were lost", words.Warning), words.Text(".")}
	if got := s.Plain(); got != "Tetragon is connected. 3 were lost." {
		t.Errorf("Plain = %q", got)
	}
}
