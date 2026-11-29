package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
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
	var stack [512]byte
	payload := appendHashPayload(stack[:0], prevHash, r)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func appendHashPayload(buf []byte, prevHash string, r Record) []byte {
	if prevHash == "" {
		prevHash = GenesisHash
	}
	buf = append(buf, "ometsuke-audit-v1|"...)
	buf = append(buf, prevHash...)
	buf = append(buf, '|')
	buf = strconv.AppendInt(buf, r.At.UTC().UnixNano(), 10)
	buf = append(buf, '|')
	buf = appendLenField(buf, string(r.Actor.Kind))
	buf = appendLenField(buf, r.Actor.Name)
	buf = appendLenField(buf, string(r.Verdict))
	buf = appendLenField(buf, string(r.Action))
	buf = appendLenField(buf, r.Subject)
	buf = appendLenField(buf, r.Detail)
	buf = appendLenField(buf, r.Reason)
	buf = appendLenField(buf, string(r.Source))
	return buf
}

func appendLenField(buf []byte, s string) []byte {
	buf = strconv.AppendInt(buf, int64(len(s)), 10)
	buf = append(buf, ':')
	buf = append(buf, s...)
	return append(buf, '|')
}

// ChainVerifier validates an append-only audit hash chain in O(1) memory and zero per-row
// heap allocations as rows stream in ascending ID order.
type ChainVerifier struct {
	buf          []byte
	hexBuf       [sha256.Size * 2]byte
	rep          ChainReport
	chainStarted bool
	expectedPrev string
}

// NewChainVerifier returns a streaming O(1)-memory audit hash-chain verifier.
func NewChainVerifier() *ChainVerifier {
	return &ChainVerifier{
		buf: make([]byte, 0, 512),
		rep: ChainReport{
			Valid:    true,
			HeadHash: GenesisHash,
		},
		expectedPrev: GenesisHash,
	}
}

// Feed checks the next audit row in ascending ID order. Returns false as soon as the chain breaks.
func (v *ChainVerifier) Feed(r Record) bool {
	v.rep.TotalRows++
	if !v.rep.Valid {
		return false
	}
	if r.PrevHash == "" && r.RowHash == "" {
		if v.chainStarted {
			v.rep.Valid = false
			v.rep.FirstBrokenID = r.ID
			v.rep.Reason = fmt.Sprintf("audit row %d is unchained after hash chain already started", r.ID)
			return false
		}
		v.rep.LegacyRows++
		return true
	}
	v.chainStarted = true
	if r.PrevHash != v.expectedPrev {
		v.rep.Valid = false
		v.rep.FirstBrokenID = r.ID
		v.rep.Reason = fmt.Sprintf("audit row %d prev_hash mismatch (possible deletion or reorder)", r.ID)
		return false
	}
	v.buf = appendHashPayload(v.buf[:0], v.expectedPrev, r)
	sum := sha256.Sum256(v.buf)
	hex.Encode(v.hexBuf[:], sum[:])
	if string(v.hexBuf[:]) != r.RowHash {
		v.rep.Valid = false
		v.rep.FirstBrokenID = r.ID
		v.rep.Reason = fmt.Sprintf("audit row %d row_hash mismatch (possible field tampering)", r.ID)
		return false
	}
	v.expectedPrev = r.RowHash
	v.rep.ChainedRows++
	return true
}

// Report finalizes and returns the verification report.
func (v *ChainVerifier) Report() ChainReport {
	rep := v.rep
	if !rep.Valid {
		return rep
	}
	if rep.TotalRows == 0 {
		rep.Reason = "Audit log is empty; hash chain intact at genesis."
		return rep
	}
	rep.HeadHash = v.expectedPrev
	if rep.ChainedRows == 0 {
		rep.Reason = fmt.Sprintf("Verified %d legacy pre-chain audit row(s); new writes will form a SHA-256 chain.", rep.LegacyRows)
	} else {
		rep.Reason = fmt.Sprintf("Verified unbroken SHA-256 chain across %d row(s) (head %s).", rep.ChainedRows, shortHex(rep.HeadHash))
	}
	return rep
}

// VerifyChain validates audit rows ordered by ascending ID.
// Pre-migration rows with empty PrevHash and RowHash are counted as LegacyRows;
// once chaining begins, every subsequent row must link cleanly to its predecessor.
func VerifyChain(rows []Record) ChainReport {
	v := NewChainVerifier()
	for _, r := range rows {
		if !v.Feed(r) {
			rep := v.Report()
			rep.TotalRows = len(rows)
			return rep
		}
	}
	return v.Report()
}

func shortHex(h string) string {
	if len(h) <= 12 {
		return h
	}
	return h[:12]
}
