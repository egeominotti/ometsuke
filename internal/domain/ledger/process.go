package ledger

import "time"

// Process is what the ledger knows about one process, keyed by exec ID.
type Process struct {
	ProcessRef
	// ExecSeen reports that the record comes from the process's own exec
	// event; otherwise it was inferred from another event that named it, as
	// its process or its parent.
	ExecSeen bool
	// Exited is when the process ended: its exit, or the exec that replaced
	// its image. Zero while it is not known to have ended.
	Exited     time.Time
	ExitSignal string
	// ExitStatus is the exit code, nil unless an exit entry gave one.
	ExitStatus *uint32
	// ReplacedBy is the exec that replaced this image in the same process,
	// empty unless one did.
	ReplacedBy ExecID
}

// ProcessUpdates returns the process records the entries imply, in order.
// For each entry, first the parent the event described, as an inferred
// record; then, for an exec that replaced its parent's image, the parent
// closed at the entry's time with ReplacedBy; then the entry's own process:
// for an exec as its exec record, for an exit with its exit time, signal
// and status, and for any other kind as an inferred record, so a process
// whose exec came before the recording, and its container, are still known.
func ProcessUpdates(es []Entry) []Process {
	if len(es) == 0 {
		return nil
	}
	n := len(es)
	for i := range es {
		e := &es[i]
		if e.ParentProcess.ExecID != "" {
			n++
		}
		if e.Kind == KindExec && e.ReplacesParent && e.Process.Parent != "" && e.Process.Parent != e.Process.ExecID {
			n++
		}
	}
	out := make([]Process, 0, n)
	for i := range es {
		e := &es[i]
		if e.ParentProcess.ExecID != "" {
			out = append(out, Process{ProcessRef: e.ParentProcess})
		}
		switch e.Kind {
		case KindExec:
			if e.ReplacesParent && e.Process.Parent != "" && e.Process.Parent != e.Process.ExecID {
				out = append(out, Process{
					ExecID:     e.Process.Parent,
					Exited:     e.At,
					ReplacedBy: e.Process.ExecID,
				})
			}
			out = append(out, Process{ProcessRef: e.Process, ExecSeen: true})
		case KindExit:
			out = append(out, Process{ProcessRef: e.Process, Exited: e.At, ExitSignal: e.ExitSignal, ExitStatus: e.ExitStatus})
		default:
			out = append(out, Process{ProcessRef: e.Process})
		}
	}
	return out
}

// Merge combines p with a newer observation of the same process. The record
// from the process's own exec wins over an inferred one: its non-zero fields
// are kept and its zero ones filled from the other; between two of the same
// kind, p wins. The end of the process (exit time, signal, status and
// ReplacedBy) is taken from newer field by field when newer sets it, and is
// never cleared, so a merge never reopens a process that ended. A PID or
// UID of 0 counts as unknown, root's UID included (see fill).
func (p Process) Merge(newer Process) Process {
	base, other := p, newer
	if newer.ExecSeen && !p.ExecSeen {
		base, other = newer, p
	}
	out := base
	out.ProcessRef = base.ProcessRef.fill(other.ProcessRef)
	out.ExecSeen = p.ExecSeen || newer.ExecSeen
	out.Exited, out.ExitSignal, out.ExitStatus, out.ReplacedBy = p.Exited, p.ExitSignal, p.ExitStatus, p.ReplacedBy
	if !newer.Exited.IsZero() {
		out.Exited = newer.Exited
	}
	if newer.ExitSignal != "" {
		out.ExitSignal = newer.ExitSignal
	}
	if newer.ExitStatus != nil {
		out.ExitStatus = newer.ExitStatus
	}
	if newer.ReplacedBy != "" {
		out.ReplacedBy = newer.ReplacedBy
	}
	return out
}

// fill returns r with each zero field taken from other. A zero PID or UID
// reads as unknown, because the mapping gives 0 to an event that carried
// no pid or uid; but UID 0 is also root's, so a root process whose other
// record names a non-zero UID takes that UID. Tetragon's uid is the
// effective UID at exec (docs/research/tetragon-events.md), so two records
// of one exec ID should not name different UIDs (inferred, not observed).
func (r ProcessRef) fill(other ProcessRef) ProcessRef {
	if r.ExecID == "" {
		r.ExecID = other.ExecID
	}
	if r.Parent == "" {
		r.Parent = other.Parent
	}
	if r.PID == 0 {
		r.PID = other.PID
	}
	if r.UID == 0 {
		r.UID = other.UID
	}
	if r.AUID == nil {
		r.AUID = other.AUID
	}
	if r.Binary == "" {
		r.Binary = other.Binary
	}
	if r.Args == "" {
		r.Args = other.Args
	}
	if r.Cwd == "" {
		r.Cwd = other.Cwd
	}
	if r.Container == "" {
		r.Container = other.Container
	}
	if !r.InInitTree {
		r.InInitTree = other.InInitTree
	}
	if r.Started.IsZero() {
		r.Started = other.Started
	}
	return r
}
