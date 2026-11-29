package apitypes

import (
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// The wire format sends every array, empty ones as [], never null; the
// mappings below always provide non-nil slices.
var (
	emptyStrings = []string{}
	emptyGaps    = []Gap{}
	emptyNodes   = []TreeNode{}
)

// wireArena batches heap allocations for optional pointers across a whole
// page or process tree so converting hundreds or thousands of records makes
// a handful of slice allocations instead of several per record.
type wireArena struct {
	times []time.Time
	ints  []int64
	strs  []string
}

func (a *wireArena) timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	a.times = append(a.times, t)
	return &a.times[len(a.times)-1]
}

func (a *wireArena) intPtr(p *uint32) *int64 {
	if p == nil {
		return nil
	}
	a.ints = append(a.ints, int64(*p))
	return &a.ints[len(a.ints)-1]
}

func (a *wireArena) strPtr(s string) *string {
	if s == "" {
		return nil
	}
	a.strs = append(a.strs, s)
	return &a.strs[len(a.strs)-1]
}

// FromEntry converts a ledger entry to its wire form. Its process carries no
// exit, since an entry only refers to its process.
func FromEntry(e ledger.Entry) Entry {
	return fromEntry(&e, nil)
}

func fromEntry(e *ledger.Entry, arena *wireArena) Entry {
	gaps := emptyGaps
	if len(e.Gaps) > 0 {
		gaps = make([]Gap, len(e.Gaps))
		for i, g := range e.Gaps {
			gaps[i] = Gap(g)
		}
	}
	var exitStatus *int64
	if arena != nil {
		exitStatus = arena.intPtr(e.ExitStatus)
	} else {
		exitStatus = int64OrNull(e.ExitStatus)
	}
	p := ledger.Process{ProcessRef: e.Process}
	return Entry{
		ID:         string(e.ID),
		At:         e.At,
		Node:       e.Node,
		Kind:       Kind(e.Kind),
		Severity:   Severity(e.Severity.String()),
		Process:    fromProcess(&p, arena),
		Hook:       e.Hook,
		Args:       strs(e.Args),
		Policy:     e.Policy,
		Tags:       strs(e.Tags),
		Action:     string(e.Action),
		Gaps:       gaps,
		ExitSignal: e.ExitSignal,
		ExitStatus: exitStatus,
	}
}

// FromProcess converts a process to its wire form; a zero start or exit
// time, which means unknown, an absent auid or exit status, and an empty
// ReplacedBy become null.
func FromProcess(p ledger.Process) Process {
	return fromProcess(&p, nil)
}

func fromProcess(p *ledger.Process, arena *wireArena) Process {
	out := Process{
		ExecID:       string(p.ExecID),
		ParentExecID: string(p.Parent),
		PID:          int64(p.PID),
		UID:          int64(p.UID),
		Binary:       p.Binary,
		Args:         p.Args,
		Cwd:          p.Cwd,
		ContainerID:  string(p.Container),
		InInitTree:   p.InInitTree,
		ExitSignal:   p.ExitSignal,
	}
	if arena != nil {
		out.Auid = arena.intPtr(p.AUID)
		out.Started = arena.timePtr(p.Started)
		out.Exited = arena.timePtr(p.Exited)
		out.ExitStatus = arena.intPtr(p.ExitStatus)
		out.ReplacedBy = arena.strPtr(string(p.ReplacedBy))
		return out
	}
	out.Auid = int64OrNull(p.AUID)
	out.Started = timeOrNull(p.Started)
	out.Exited = timeOrNull(p.Exited)
	out.ExitStatus = int64OrNull(p.ExitStatus)
	if p.ReplacedBy != "" {
		out.ReplacedBy = new(string(p.ReplacedBy))
	}
	return out
}

// int64OrNull widens an optional number; nil stays nil.
func int64OrNull(p *uint32) *int64 {
	if p == nil {
		return nil
	}
	return new(int64(*p))
}

// timeOrNull is nil for the zero time and a pointer to t otherwise.
func timeOrNull(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// FromDetail converts an entry with its context to its wire form.
func FromDetail(d ledger.Detail) EntryDetail {
	lineage := make([]Process, 0, len(d.Lineage))
	for _, p := range d.Lineage {
		lineage = append(lineage, FromProcess(p))
	}
	return EntryDetail{
		Entry:   FromEntry(d.Entry),
		Process: FromProcess(d.Process),
		Container: Container{
			ID:    string(d.Container.ID),
			Name:  d.Container.Name,
			Image: d.Container.Image,
		},
		Lineage: lineage,
	}
}

// FromPage converts a page of entries to its wire form; next is the encoded
// cursor, or null on the last page.
func FromPage(p ledger.Page) EntryPage {
	var nTimes, nInts int
	for i := range p.Entries {
		e := &p.Entries[i]
		if !e.Process.Started.IsZero() {
			nTimes++
		}
		if e.Process.AUID != nil {
			nInts++
		}
		if e.ExitStatus != nil {
			nInts++
		}
	}
	arena := wireArena{
		times: make([]time.Time, 0, nTimes),
		ints:  make([]int64, 0, nInts),
	}
	out := EntryPage{Entries: make([]Entry, len(p.Entries))}
	for i := range p.Entries {
		out.Entries[i] = fromEntry(&p.Entries[i], &arena)
	}
	if p.Next != nil {
		next := EncodeCursor(*p.Next)
		out.Next = &next
	}
	return out
}

// FromTree converts a container's process tree to its wire form.
func FromTree(t ledger.Tree) ProcessTree {
	var nTimes, nInts, nStrs int
	countTreePointers(t.Roots, &nTimes, &nInts, &nStrs)
	arena := wireArena{
		times: make([]time.Time, 0, nTimes),
		ints:  make([]int64, 0, nInts),
		strs:  make([]string, 0, nStrs),
	}
	return ProcessTree{Roots: treeNodes(t.Roots, &arena), Truncated: t.Truncated}
}

func countTreePointers(ns []ledger.TreeNode, nTimes, nInts, nStrs *int) {
	for i := range ns {
		p := &ns[i].Process
		if !p.Started.IsZero() {
			*nTimes++
		}
		if !p.Exited.IsZero() {
			*nTimes++
		}
		if p.AUID != nil {
			*nInts++
		}
		if p.ExitStatus != nil {
			*nInts++
		}
		if p.ReplacedBy != "" {
			*nStrs++
		}
		if len(ns[i].Children) > 0 {
			countTreePointers(ns[i].Children, nTimes, nInts, nStrs)
		}
	}
}

func treeNodes(ns []ledger.TreeNode, arena *wireArena) []TreeNode {
	if len(ns) == 0 {
		return emptyNodes
	}
	out := make([]TreeNode, len(ns))
	for i := range ns {
		out[i] = TreeNode{
			Process:  fromProcess(&ns[i].Process, arena),
			Children: treeNodes(ns[i].Children, arena),
		}
	}
	return out
}

// strs copies s into a slice that is never nil.
func strs(s []string) []string {
	if len(s) == 0 {
		return emptyStrings
	}
	return append(make([]string, 0, len(s)), s...)
}

// ToQuery converts the listEntries parameters to a ledger query. A value the
// contract does not allow, such as an unknown kind or severity, a malformed
// cursor or a limit outside 1 to ledger.MaxLimit, is errs.ErrInvalid. An
// absent limit is left zero for the use case to default.
func ToQuery(p ListEntriesParams) (ledger.Query, error) {
	var q ledger.Query
	if p.Kind != nil {
		for _, k := range *p.Kind {
			kind := ledger.Kind(k)
			if !kind.Valid() {
				return ledger.Query{}, fmt.Errorf("kind %q: %w", k, errs.ErrInvalid)
			}
			q.Kinds = append(q.Kinds, kind)
		}
	}
	if p.MinSeverity != nil {
		s, err := ledger.ParseSeverity(string(*p.MinSeverity))
		if err != nil {
			return ledger.Query{}, fmt.Errorf("min_severity: %w", err)
		}
		q.MinSeverity = s
	}
	if p.Container != nil {
		q.Container = ledger.ContainerID(*p.Container)
	}
	if p.Policy != nil {
		q.Policy = *p.Policy
	}
	if p.Node != nil {
		q.Node = *p.Node
	}
	if p.Before != nil {
		c, err := DecodeCursor(*p.Before)
		if err != nil {
			return ledger.Query{}, fmt.Errorf("before: %w", err)
		}
		q.Before = &c
	}
	if p.Limit != nil {
		if *p.Limit < 1 || *p.Limit > ledger.MaxLimit {
			return ledger.Query{}, fmt.Errorf("limit %d is outside 1 to %d: %w", *p.Limit, ledger.MaxLimit, errs.ErrInvalid)
		}
		q.Limit = *p.Limit
	}
	return q, nil
}
