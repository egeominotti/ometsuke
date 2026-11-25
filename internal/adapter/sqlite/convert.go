package sqlite

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"time"
)

// nanos stores t as UTC Unix nanoseconds; the zero time becomes 0.
func nanos(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UTC().UnixNano()
}

// fromNanos is the inverse of nanos: 0 reads back as the zero time.
func fromNanos(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n).UTC()
}

// listJSON lets a list hold text that is not UTF-8, as event text can: it
// is stored as U+FFFD rather than refused, as encoding/json's v1 API did.
var listJSON = jsontext.AllowInvalidUTF8(true)

// noItems is how an empty list is stored, and most lists of a row are empty.
const noItems = "[]"

// toJSON encodes a string-like slice as a JSON array; nil becomes [].
func toJSON[T ~string](v []T) (string, error) {
	if len(v) == 0 {
		return noItems, nil
	}
	b, err := json.Marshal(v, listJSON)
	if err != nil {
		return "", fmt.Errorf("encode list: %w", err)
	}
	return string(b), nil
}

// fromJSON decodes a JSON array; an empty array becomes nil.
func fromJSON[T ~string](s string) ([]T, error) {
	if s == noItems {
		return nil, nil
	}
	var v []T
	if err := json.Unmarshal([]byte(s), &v, listJSON); err != nil {
		return nil, fmt.Errorf("decode list %q: %w", s, err)
	}
	if len(v) == 0 {
		return nil, nil
	}
	return v, nil
}

// nullable stores an optional number; nil becomes NULL.
func nullable(p *uint32) any {
	if p == nil {
		return nil
	}
	return int64(*p)
}

// fromNullable is the inverse of nullable. A number that does not fit in
// 32 bits without a sign, which only a damaged database holds, is an error.
func fromNullable(n sql.NullInt64) (*uint32, error) {
	if !n.Valid {
		return nil, nil
	}
	if n.Int64 < 0 || n.Int64 > math.MaxUint32 {
		return nil, fmt.Errorf("stored number %d does not fit in 32 bits", n.Int64)
	}
	return new(uint32(n.Int64)), nil
}
