package apitypes

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// EncodeCursor returns c as an opaque string: the base64url encoding, without
// padding, of "<unixnano>:<id>".
func EncodeCursor(c ledger.Cursor) string {
	raw := strconv.FormatInt(c.At.UnixNano(), 10) + ":" + string(c.ID)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor reverses EncodeCursor. Malformed input is errs.ErrInvalid.
func DecodeCursor(s string) (ledger.Cursor, error) {
	malformed := fmt.Errorf("malformed cursor: %w", errs.ErrInvalid)
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return ledger.Cursor{}, malformed
	}
	nanos, id, ok := strings.Cut(string(raw), ":")
	if !ok || id == "" {
		return ledger.Cursor{}, malformed
	}
	n, err := strconv.ParseInt(nanos, 10, 64)
	if err != nil {
		return ledger.Cursor{}, malformed
	}
	return ledger.Cursor{At: time.Unix(0, n).UTC(), ID: ledger.EntryID(id)}, nil
}
