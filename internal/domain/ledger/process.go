package ledger

import "time"

// Process is what the ledger knows about one process, keyed by exec ID.
type Process struct {
	ProcessRef
	Exited     time.Time
	ExitSignal string
}

// ProcessUpdates returns one Process per exec or exit entry, in order. An exit
// entry yields its process reference plus the exit time and signal. Entries of
// any other kind give nothing.
func ProcessUpdates(es []Entry) []Process {
	var out []Process
	for _, e := range es {
		switch e.Kind {
		case KindExec:
			out = append(out, Process{ProcessRef: e.Process})
		case KindExit:
			out = append(out, Process{ProcessRef: e.Process, Exited: e.At, ExitSignal: e.ExitSignal})
		}
	}
	return out
}

// Merge combines p with a newer observation of the same process. Every
// non-zero field of p is kept and zero ones are filled from newer; the exit
// time and signal are taken from newer when it sets them.
func (p Process) Merge(newer Process) Process {
	out := p
	if out.ExecID == "" {
		out.ExecID = newer.ExecID
	}
	if out.Parent == "" {
		out.Parent = newer.Parent
	}
	if out.PID == 0 {
		out.PID = newer.PID
	}
	if out.UID == 0 {
		out.UID = newer.UID
	}
	if out.Binary == "" {
		out.Binary = newer.Binary
	}
	if out.Args == "" {
		out.Args = newer.Args
	}
	if out.Container == "" {
		out.Container = newer.Container
	}
	if !out.InInitTree {
		out.InInitTree = newer.InInitTree
	}
	if out.Started.IsZero() {
		out.Started = newer.Started
	}
	if !newer.Exited.IsZero() {
		out.Exited = newer.Exited
	}
	if newer.ExitSignal != "" {
		out.ExitSignal = newer.ExitSignal
	}
	return out
}
