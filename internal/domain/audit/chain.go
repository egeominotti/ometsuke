package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// GenesisHash anchors the first hash-chained audit row.
const GenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

// ChainReport summarizes cryptographic tamper-evidence verification of the audit log.
type ChainReport struct {
	Valid         bool   `json:"valid"`
	TotalRows     int    `json:"total_rows"`
	ChainedRows   int    `json:"chained_rows"`
	LegacyRows    int    `json:"legacy_rows"`
	HeadHash      string `json:"head_hash"`
	FirstBrokenID int64  `json:"first_broken_id,omitempty"`
	Reason        string `json:"reason"`
}

// ComputeHash derives the deterministic SHA-256 hash-chain digest for one audit record.
// ID is intentionally excluded so the digest can be written in a single append-only INSERT.
func ComputeHash(prevHash string, r Record) string {
	if prevHash == "" {
		prevHash = GenesisHash
	}
	var b strings.Builder
	b.Grow(256)
	b.WriteString("ometsuke-audit-v1|")
	b.WriteString(prevHash)
	b.WriteByte('|')
	b.WriteString(strconv.FormatInt(r.At.UTC().UnixNano(), 10))
	b.WriteByte('|')
	writeLenField(&b, string(r.Actor.Kind))
	writeLenField(&b, r.Actor.Name)
	writeLenField(&b, string(r.Verdict))
	writeLenField(&b, string(r.Action))
	writeLenField(&b, r.Subject)
	writeLenField(&b, r.Detail)
	writeLenField(&b, r.Reason)
	writeLenField(&b, string(r.Source))
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func writeLenField(b *strings.Builder, s string) {
	b.WriteString(strconv.Itoa(len(s)))
	b.WriteByte(':')
	b.WriteString(s)
	b.WriteByte('|')
}

// VerifyChain validates audit rows ordered by ascending ID.
// Pre-migration rows with empty PrevHash and RowHash are counted as LegacyRows;
// once chaining begins, every subsequent row must link cleanly to its predecessor.
func VerifyChain(rows []Record) ChainReport {
	rep := ChainReport{
		Valid:     true,
		TotalRows: len(rows),
		HeadHash:  GenesisHash,
	}
	if len(rows) == 0 {
		rep.Reason = "Audit log is empty; hash chain intact at genesis."
		return rep
	}

	chainStarted := false
	expectedPrev := GenesisHash
	for _, r := range rows {
		if r.PrevHash == "" && r.RowHash == "" {
			if chainStarted {
				rep.Valid = false
				rep.FirstBrokenID = r.ID
				rep.Reason = fmt.Sprintf("audit row %d is unchained after hash chain already started", r.ID)
				return rep
			}
			rep.LegacyRows++
			continue
		}
		chainStarted = true
		if r.PrevHash != expectedPrev {
			rep.Valid = false
			rep.FirstBrokenID = r.ID
			rep.Reason = fmt.Sprintf("audit row %d prev_hash mismatch (possible deletion or reorder)", r.ID)
			return rep
		}
		want := ComputeHash(expectedPrev, r)
		if r.RowHash != want {
			rep.Valid = false
			rep.FirstBrokenID = r.ID
			rep.Reason = fmt.Sprintf("audit row %d row_hash mismatch (possible field tampering)", r.ID)
			return rep
		}
		expectedPrev = r.RowHash
		rep.ChainedRows++
	}
	rep.HeadHash = expectedPrev
	if rep.ChainedRows == 0 {
		rep.Reason = fmt.Sprintf("Verified %d legacy pre-chain audit row(s); new writes will form a SHA-256 chain.", rep.LegacyRows)
	} else {
		rep.Reason = fmt.Sprintf("Verified unbroken SHA-256 chain across %d row(s) (head %s).", rep.ChainedRows, shortHex(rep.HeadHash))
	}
	return rep
}

func shortHex(h string) string {
	if len(h) <= 12 {
		return h
	}
	return h[:12]
}
