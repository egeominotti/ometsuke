package ledger

import (
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// The lengths of a container ID a person or a client may give: Docker's
// short ID has 12 hex characters, its full ID 64. Tetragon reports the
// first 31, so a stored ID and an asked one are matched by prefix.
const (
	MinContainerIDLength = 12
	MaxContainerIDLength = 64
)

// MatchContainer returns the one known container ID that asked names. asked
// must be 12 to 64 hex characters, in either case; it names a known ID when
// one is a prefix of the other, so a full or short Docker ID finds the
// 31-character ID Tetragon reported. A malformed ID, or one that names more
// than one known ID, is errs.ErrInvalid; one that names none is
// errs.ErrNotFound.
func MatchContainer(asked string, known []ContainerID) (ContainerID, error) {
	id := strings.ToLower(asked)
	if len(id) < MinContainerIDLength || len(id) > MaxContainerIDLength || strings.Trim(id, "0123456789abcdef") != "" {
		return "", fmt.Errorf("container id %q is not %d to %d hex characters: %w",
			asked, MinContainerIDLength, MaxContainerIDLength, errs.ErrInvalid)
	}
	var found []string
	for _, k := range known {
		if strings.HasPrefix(string(k), id) || (len(k) >= MinContainerIDLength && strings.HasPrefix(id, string(k))) {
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
