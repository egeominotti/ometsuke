package apitypes

import (
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// The wire format sends every array, empty ones as [], never null; the
// mappings below always allocate them.

// FromEntry converts a ledger entry to its wire form. Its process carries no
// exit, since an entry only refers to its process.
func FromEntry(e ledger.Entry) Entry {
	gaps := make([]Gap, 0, len(e.Gaps))
	for _, g := range e.Gaps {
		gaps = append(gaps, Gap(g))
	}
	return Entry{
		ID:         string(e.ID),
		At:         e.At,
		Node:       e.Node,
		Kind:       Kind(e.Kind),
		Severity:   Severity(e.Severity.String()),
		Process:    FromProcess(ledger.Process{ProcessRef: e.Process}),
		Hook:       e.Hook,
		Args:       strs(e.Args),
		Policy:     e.Policy,
		Tags:       strs(e.Tags),
		Action:     string(e.Action),
		Gaps:       gaps,
		ExitSignal: e.ExitSignal,
		ExitStatus: int64OrNull(e.ExitStatus),
	}
}

// FromProcess converts a process to its wire form; a zero start or exit
// time, which means unknown, an absent auid or exit status, and an empty
// ReplacedBy become null.
func FromProcess(p ledger.Process) Process {
	out := Process{
		ExecID:       string(p.ExecID),
		ParentExecID: string(p.Parent),
		PID:          int64(p.PID),
		UID:          int64(p.UID),
		Auid:         int64OrNull(p.AUID),
		Binary:       p.Binary,
		Args:         p.Args,
		Cwd:          p.Cwd,
		ContainerID:  string(p.Container),
		InInitTree:   p.InInitTree,
		Started:      timeOrNull(p.Started),
		Exited:       timeOrNull(p.Exited),
		ExitSignal:   p.ExitSignal,
		ExitStatus:   int64OrNull(p.ExitStatus),
	}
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
	out := EntryPage{Entries: make([]Entry, 0, len(p.Entries))}
	for _, e := range p.Entries {
		out.Entries = append(out.Entries, FromEntry(e))
	}
	if p.Next != nil {
		next := EncodeCursor(*p.Next)
		out.Next = &next
	}
	return out
}

// FromTree converts a container's process tree to its wire form.
func FromTree(t ledger.Tree) ProcessTree {
	return ProcessTree{Roots: treeNodes(t.Roots), Truncated: t.Truncated}
}

func treeNodes(ns []ledger.TreeNode) []TreeNode {
	out := make([]TreeNode, 0, len(ns))
	for _, n := range ns {
		out = append(out, TreeNode{Process: FromProcess(n.Process), Children: treeNodes(n.Children)})
	}
	return out
}

// strs copies s into a slice that is never nil.
func strs(s []string) []string {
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
