package screen

import "testing"

func TestNormalizationPreservesValidReplacementRunesAndRepairsInvalidBytes(t *testing.T) {
	const text = "a\ufffd\xff B\xe2z"
	if got, want := normalize(text), "a\ufffd\ufffdb\ufffdz"; got != want {
		t.Errorf("normalize returned %q, want %q", got, want)
	}
}
