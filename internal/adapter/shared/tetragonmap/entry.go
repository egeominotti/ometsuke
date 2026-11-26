// Package tetragonmap turns Tetragon protobuf events into ledger entries.
package tetragonmap

import (
	"errors"
	"strings"
	"time"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// ErrNotProcessEvent reports an event that is not a process event the ledger records.
var ErrNotProcessEvent = errors.New("not a process event")

// Entry maps one Tetragon event to a ledger entry.
func Entry(ev *tetragon.GetEventsResponse) (ledger.Entry, error) {
	f, ok := fields(ev)
	if !ok {
		return ledger.Entry{}, ErrNotProcessEvent
	}
	f.At = utc(ev.GetTime())
	f.Node = ev.GetNodeName()
	return ledger.NewEntry(f)
}

// fields maps the event body; ok is false for events that are not process events.
func fields(ev *tetragon.GetEventsResponse) (f ledger.EntryFields, ok bool) {
	switch e := ev.GetEvent().(type) {
	case *tetragon.GetEventsResponse_ProcessExec:
		f = base(ledger.KindExec, e.ProcessExec.GetProcess(), e.ProcessExec.GetParent())
		f.ReplacesParent = replacesParent(e.ProcessExec.GetProcess(), e.ProcessExec.GetParent())
	case *tetragon.GetEventsResponse_ProcessExit:
		f = base(ledger.KindExit, e.ProcessExit.GetProcess(), e.ProcessExit.GetParent())
		f.ExitSignal = e.ProcessExit.GetSignal()
		f.ExitStatus = new(e.ProcessExit.GetStatus())
	case *tetragon.GetEventsResponse_ProcessKprobe:
		k := e.ProcessKprobe
		f = base(ledger.KindKprobe, k.GetProcess(), k.GetParent())
		f.Hook = k.GetFunctionName()
		if f.Hook == "security_file_open" && len(k.GetArgs()) != 0 {
			// Tetragon v1.8 serializes both struct path and dentry values as
			// path_arg. A dentry can stop at a mount boundary.
			file := k.GetArgs()[0].GetFileArg()
			f.ResolvedFileOpen = file.GetFlags() == "" && file.GetPath() != ""
		}
		policy(&f, k.GetPolicyName(), k.GetTags(), k.GetAction(), k.GetArgs())
	case *tetragon.GetEventsResponse_ProcessTracepoint:
		t := e.ProcessTracepoint
		f = base(ledger.KindTracepoint, t.GetProcess(), t.GetParent())
		f.Hook = t.GetSubsys() + "/" + t.GetEvent()
		policy(&f, t.GetPolicyName(), t.GetTags(), t.GetAction(), t.GetArgs())
	case *tetragon.GetEventsResponse_ProcessUprobe:
		u := e.ProcessUprobe
		f = base(ledger.KindUprobe, u.GetProcess(), u.GetParent())
		f.Hook = u.GetPath() + ":" + u.GetSymbol()
		policy(&f, u.GetPolicyName(), u.GetTags(), u.GetAction(), u.GetArgs())
	case *tetragon.GetEventsResponse_ProcessLsm:
		l := e.ProcessLsm
		f = base(ledger.KindLSM, l.GetProcess(), l.GetParent())
		f.Hook = l.GetFunctionName()
		policy(&f, l.GetPolicyName(), l.GetTags(), l.GetAction(), l.GetArgs())
	case *tetragon.GetEventsResponse_ProcessUsdt:
		u := e.ProcessUsdt
		f = base(ledger.KindUSDT, u.GetProcess(), u.GetParent())
		f.Hook = u.GetProvider() + ":" + u.GetName()
		policy(&f, u.GetPolicyName(), u.GetTags(), u.GetAction(), u.GetArgs())
	case *tetragon.GetEventsResponse_ProcessLoader:
		f = base(ledger.KindLoader, e.ProcessLoader.GetProcess(), e.ProcessLoader.GetParent())
		f.Hook = e.ProcessLoader.GetPath()
	default:
		return ledger.EntryFields{}, false
	}
	return f, true
}

// base fills the fields every process event shares: the process, its gaps
// and the parent the event describes.
func base(kind ledger.Kind, p, parent *tetragon.Process) ledger.EntryFields {
	return ledger.EntryFields{
		Kind:          kind,
		Process:       processRef(p),
		Gaps:          gaps(p.GetFlags()),
		ParentProcess: processRef(parent),
	}
}

// processRef maps a Tetragon process; a nil process and absent wrappers
// become zero values, and an absent auid stays nil.
func processRef(p *tetragon.Process) ledger.ProcessRef {
	ref := ledger.ProcessRef{
		ExecID:     ledger.ExecID(p.GetExecId()),
		Parent:     ledger.ExecID(p.GetParentExecId()),
		PID:        p.GetPid().GetValue(),
		UID:        p.GetUid().GetValue(),
		Binary:     p.GetBinary(),
		Args:       p.GetArguments(),
		Cwd:        p.GetCwd(),
		Container:  ledger.ContainerID(p.GetDocker()),
		InInitTree: p.GetInInitTree().GetValue(),
	}
	if a := p.GetAuid(); a != nil {
		ref.AUID = new(a.GetValue())
	}
	ref.Started = utc(p.GetStartTime())
	return ref
}

// utc converts ts to UTC; a nil timestamp becomes the zero time.
func utc(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime().UTC()
}

// policy fills the fields that only policy-driven events carry.
func policy(f *ledger.EntryFields, name string, tags []string, a tetragon.KprobeAction, args []*tetragon.KprobeArgument) {
	f.Policy = name
	f.Tags = tags
	f.Action = action(a)
	f.Args = argTexts(args)
}

// action converts a Tetragon action to its lower-case name without the enum prefix.
func action(a tetragon.KprobeAction) ledger.Action {
	if a == tetragon.KprobeAction_KPROBE_ACTION_UNKNOWN {
		return ledger.ActionNone
	}
	return ledger.Action(strings.ToLower(strings.TrimPrefix(a.String(), "KPROBE_ACTION_")))
}
