package ledger_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// The lab container: Tetragon reported its first 31 characters.
const (
	full   = "79468db89ca1f24eedc282e9a74ba9342ccc977f9f6a867393ba020b956195d1"
	stored = ledger.ContainerID("79468db89ca1f24eedc282e9a74ba93")
)

func TestMatchContainerByPrefixEitherWay(t *testing.T) {
	known := []ledger.ContainerID{"9c41d07be2a1f3c5d8e0b7a6c4f2e1d", stored}
	for _, asked := range []string{full, full[:12], string(stored), strings.ToUpper(full[:20])} {
		got, err := ledger.MatchContainer(asked, known)
		if err != nil || got != stored {
			t.Errorf("MatchContainer(%q) = %q, %v, want %q", asked, got, err, stored)
		}
	}
}

func TestMatchContainerUnknownIsNotFound(t *testing.T) {
	_, err := ledger.MatchContainer("0123456789ab", []ledger.ContainerID{stored})
	if !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	// The stored ID is longer than the asked one but is not its prefix.
	_, err = ledger.MatchContainer(full[:30]+"00", []ledger.ContainerID{stored})
	if !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("diverging after 30 characters: err = %v, want ErrNotFound", err)
	}
}

func TestMatchContainerAmbiguousNamesThem(t *testing.T) {
	other := ledger.ContainerID(full[:12] + "0000000000000000000")
	_, err := ledger.MatchContainer(full[:12], []ledger.ContainerID{stored, other})
	if !errors.Is(err, errs.ErrInvalid) || !strings.Contains(err.Error(), string(stored)) || !strings.Contains(err.Error(), string(other)) {
		t.Fatalf("err = %v, want ErrInvalid naming both IDs", err)
	}
}

func TestMatchContainerRejectsMalformedIDs(t *testing.T) {
	for _, asked := range []string{"", full[:11], full + "0", "79468db89ca1-x", "c1"} {
		if _, err := ledger.MatchContainer(asked, []ledger.ContainerID{stored}); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("MatchContainer(%q) = %v, want ErrInvalid", asked, err)
		}
	}
}

// TestMatchContainerExactWinsOverPrefix: a stored ID that is exactly the
// asked one is the answer, even when it is also a prefix of another stored
// ID or another stored ID is a prefix of it.
func TestMatchContainerExactWinsOverPrefix(t *testing.T) {
	longer := ledger.ContainerID(string(stored) + "0")
	short := ledger.ContainerID(full[:12])
	for _, c := range []struct {
		asked string
		known []ledger.ContainerID
	}{
		{string(stored), []ledger.ContainerID{stored, longer}},
		{string(stored), []ledger.ContainerID{short, stored}},
		{strings.ToUpper(string(stored)), []ledger.ContainerID{short, stored, longer}},
		{full[:12], []ledger.ContainerID{short, stored}},
	} {
		want := ledger.ContainerID(strings.ToLower(c.asked))
		if got, err := ledger.MatchContainer(c.asked, c.known); err != nil || got != want {
			t.Errorf("MatchContainer(%q, %v) = %q, %v, want %q", c.asked, c.known, got, err, want)
		}
	}
}

func TestCheckContainerRef(t *testing.T) {
	if err := ledger.CheckContainerRef(stored); err != nil {
		t.Errorf("CheckContainerRef(%q) = %v, want nil", stored, err)
	}
	for _, ref := range []ledger.ContainerID{"", "c1", stored[:11], ledger.ContainerID(strings.ToUpper(string(stored))), "79468db89ca1-x", full + "0"} {
		if err := ledger.CheckContainerRef(ref); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("CheckContainerRef(%q) = %v, want ErrInvalid", ref, err)
		}
	}
}
