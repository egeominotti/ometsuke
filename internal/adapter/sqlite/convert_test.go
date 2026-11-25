package sqlite

import (
	"slices"
	"testing"
)

func TestListJSONRoundTrips(t *testing.T) {
	for _, c := range []struct {
		name string
		in   []string
		want []string
	}{
		{"nil", nil, nil},
		{"empty", []string{}, nil},
		{"text", []string{"a\nb", `"q"`, "</script>&", " "}, []string{"a\nb", `"q"`, "</script>&", " "}},
		// Event text is attacker-controlled: a byte that is not UTF-8 is
		// stored as U+FFFD, never refused, so the entry is not lost.
		{"invalid UTF-8", []string{"a\xffb"}, []string{"a�b"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, err := toJSON(c.in)
			if err != nil {
				t.Fatalf("toJSON: %v", err)
			}
			got, err := fromJSON[string](s)
			if err != nil {
				t.Fatalf("fromJSON(%q): %v", s, err)
			}
			if !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
				t.Fatalf("round trip of %q = %q (stored %q), want %q", c.in, got, s, c.want)
			}
		})
	}
}

func TestListJSONReadsWhatEarlierBuildsStored(t *testing.T) {
	// encoding/json's v1 API escaped <, > and & and wrote [] for no items;
	// json/v2 writes them as they are. Both forms read back the same.
	for stored, want := range map[string][]string{
		`[]`:                                 nil,
		"[\"\\u003c/script\\u003e\\u0026\"]": {"</script>&"},
		`["</script>&"]`:                     {"</script>&"},
		"[\"\\ufffd\"]":                      {"\uFFFD"},
	} {
		got, err := fromJSON[string](stored)
		if err != nil || !slices.Equal(got, want) || (got == nil) != (want == nil) {
			t.Errorf("fromJSON(%q) = %q, %v; want %q", stored, got, err, want)
		}
	}
}
