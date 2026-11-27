package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// ExecID identifies a process by its exec event, never by PID.
type ExecID string

// ContainerID identifies the container a process runs in.
type ContainerID string

// EntryID identifies a ledger entry.
type EntryID string

// ProcessRef describes a process as one event saw it. Binary, Args and Cwd
// are data taken verbatim from the event.
type ProcessRef struct {
	ExecID   ExecID
	Parent   ExecID
	PID, UID uint32
	// AUID is the audit (login) user ID, nil when the event did not carry
	// one. 4294967295 means the process has no login session.
	AUID       *uint32
	Binary     string
	Args       string
	Cwd        string
	Container  ContainerID
	InInitTree bool
	Started    time.Time
}

// EntryFields is everything an entry carries except its derived ID and severity.
type EntryFields struct {
	At      time.Time
	Node    string
	Kind    Kind
	Process ProcessRef
	Hook    string
	Args    []string
	// ResolvedFileOpen records that the file-open hook's first displayed
	// argument was a resolved file. Older ledger rows lack this proof.
	ResolvedFileOpen bool
	Policy           string
	Tags             []string
	Action           Action
	Gaps             []Gap
	ExitSignal       string
	// ExitStatus is the exit code of an exit entry, nil on other kinds.
	ExitStatus *uint32

	// ParentProcess is the parent as the event described it, zero when the
	// event named none. ReplacesParent reports an exec that replaced the
	// image of the same process instead of starting a new one, so the
	// parent is the image it replaced. Neither is stored with the entry:
	// ProcessUpdates turns them into process records.
	ParentProcess  ProcessRef
	ReplacesParent bool
}

// Entry is one validated record in the ledger.
type Entry struct {
	ID       EntryID
	Severity Severity
	EntryFields
}

// NewEntry validates f and derives the entry ID and severity.
func NewEntry(f EntryFields) (Entry, error) {
	switch {
	case f.At.IsZero():
		return Entry{}, fmt.Errorf("at is zero: %w", errs.ErrInvalid)
	case f.Node == "":
		return Entry{}, fmt.Errorf("node is empty: %w", errs.ErrInvalid)
	case !f.Kind.Valid():
		return Entry{}, fmt.Errorf("kind %q: %w", f.Kind, errs.ErrInvalid)
	case f.Process.ExecID == "":
		return Entry{}, fmt.Errorf("process exec id is empty: %w", errs.ErrInvalid)
	}
	return Entry{ID: deriveID(f), Severity: Classify(f.Tags, f.Action), EntryFields: f}, nil
}

// deriveID hashes the identifying fields so equal events get equal IDs.
func deriveID(f EntryFields) EntryID {
	var stack [256]byte
	b := stack[:0]
	b = append(b, f.Node...)
	b = append(b, 0)
	b = strconv.AppendInt(b, f.At.UnixNano(), 10)
	b = append(b, 0)
	b = append(b, f.Process.ExecID...)
	b = append(b, 0)
	b = append(b, f.Kind...)
	b = append(b, 0)
	b = append(b, f.Hook...)
	sum := sha256.Sum256(b)
	var dst [16]byte
	hex.Encode(dst[:], sum[:8])
	return EntryID(dst[:])
}
