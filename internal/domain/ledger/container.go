package ledger

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// The lengths of a container ID a person or a client may give: Docker's
// short ID has 12 hex characters, its full ID 64. Tetragon reports the
// first 31, so a stored ID and an asked one are matched by prefix.
const (
	MinContainerIDLength = 12
	MaxContainerIDLength = 64
	// ContainerMatchLimit is the most stored IDs one lookup reads: enough to
	// tell one match from several, and to name them.
	ContainerMatchLimit = 10
)

// ParseContainerRef checks that asked is 12 to 64 hex characters, in either
// case, and returns it in lower case; anything else is errs.ErrInvalid. A
// stored ID with other characters cannot be named this way.
func ParseContainerRef(asked string) (ContainerID, error) {
	id := strings.ToLower(asked)
	if len(id) < MinContainerIDLength || len(id) > MaxContainerIDLength || strings.Trim(id, "0123456789abcdef") != "" {
		return "", fmt.Errorf("container id %q is not %d to %d hex characters: %w",
			asked, MinContainerIDLength, MaxContainerIDLength, errs.ErrInvalid)
	}
	return ContainerID(id), nil
}

// NamesContainer reports whether ref, a parsed reference, names the stored
// ID: ref is a prefix of it, or it is a prefix of ref and at least
// MinContainerIDLength long, so a full or short Docker ID finds the
// 31-character ID Tetragon reported.
func NamesContainer(ref, stored ContainerID) bool {
	return strings.HasPrefix(string(stored), string(ref)) ||
		(len(stored) >= MinContainerIDLength && strings.HasPrefix(string(ref), string(stored)))
}

// CheckContainerRef refuses, with errs.ErrInvalid, a reference that is not
// what ParseContainerRef returns: one a repository must not be asked to
// match.
func CheckContainerRef(ref ContainerID) error {
	if parsed, err := ParseContainerRef(string(ref)); err != nil || parsed != ref {
		return fmt.Errorf("container reference %q is not parsed: %w", ref, errs.ErrInvalid)
	}
	return nil
}

// MatchContainer returns the one known container ID that asked names (see
// ParseContainerRef and NamesContainer). A known ID equal to asked is the
// answer whatever else asked names. Otherwise a malformed ID, or one that
// names more than one known ID, is errs.ErrInvalid; one that names none is
// errs.ErrNotFound.
func MatchContainer(asked string, known []ContainerID) (ContainerID, error) {
	ref, err := ParseContainerRef(asked)
	if err != nil {
		return "", err
	}
	if slices.Contains(known, ref) {
		return ref, nil
	}
	var found []string
	for _, k := range known {
		if NamesContainer(ref, k) {
			found = append(found, string(k))
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("container %q: %w", asked, errs.ErrNotFound)
	case 1:
		return ContainerID(found[0]), nil
	}
	return "", fmt.Errorf("container id %q is ambiguous: it matches %s: %w",
		asked, strings.Join(found, ", "), errs.ErrInvalid)
}
