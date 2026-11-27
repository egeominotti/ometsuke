package egress

import (
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// RecoveryReceipt records what the privileged local CLI requested or verified.
// Owner is the SHA-256 of the canonical data-directory path.
type RecoveryReceipt struct {
	ID, Owner, Key, Generation, Mode string
	At                               time.Time
}

func (r RecoveryReceipt) Check() error {
	for _, hash := range []string{r.ID, r.Owner} {
		if len(hash) != 64 || strings.ToLower(hash) != hash {
			return errors.New("invalid local recovery receipt identity")
		}
		if _, err := hex.DecodeString(hash); err != nil {
			return err
		}
	}
	for _, field := range []string{r.Key, r.Generation} {
		if len(field) == 0 || len(field) > 300 || strings.ContainsFunc(field, func(c rune) bool { return c < 33 || c > 126 }) {
			return errors.New("invalid recovery workload identity")
		}
	}
	if r.At.IsZero() || !r.At.Equal(time.Unix(0, r.At.UnixNano())) {
		return errors.New("invalid local recovery time")
	}
	switch r.Mode {
	case "requested", "observe", "inactive", "unverified":
		return nil
	default:
		return errors.New("invalid local recovery outcome")
	}
}

// A command can have one request and one result, even if importing either is retried.
func (r RecoveryReceipt) Phase() string {
	if r.Mode == "requested" {
		return "request"
	}
	return "result"
}
