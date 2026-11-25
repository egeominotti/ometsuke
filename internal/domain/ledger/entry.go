package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// ExecID identifies a process by its exec event, never by PID.
type ExecID string

// ContainerID identifies the container a process runs in.
type ContainerID string

// EntryID identifies a ledger entry.
type EntryID string

// ProcessRef describes the process an entry is about. Binary and Args are data
// taken verbatim from the event.
type ProcessRef struct {
	ExecID     ExecID
	Parent     ExecID
	PID, UID   uint32
	Binary     string
	Args       string
	Container  ContainerID
	InInitTree bool
	Started    time.Time
}

// EntryFields is everything an entry carries except its derived ID and severity.
type EntryFields struct {
	At         time.Time
	Node       string
	Kind       Kind
	Process    ProcessRef
	Hook       string
	Args       []string
	Policy     string
	Tags       []string
	Action     Action
	Gaps       []Gap
	ExitSignal string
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
	key := strings.Join([]string{
		f.Node,
		strconv.FormatInt(f.At.UnixNano(), 10),
		string(f.Process.ExecID),
		string(f.Kind),
		f.Hook,
	}, "\x00")
	sum := sha256.Sum256([]byte(key))
	return EntryID(hex.EncodeToString(sum[:8]))
}
