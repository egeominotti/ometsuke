package ledger

import (
	"cmp"
	"slices"
)

// LineageLimit is the default number of ancestors a lineage walk returns.
const LineageLimit = 32

// Lineage returns the ancestors of start, nearest first. It stops at an empty
// or unknown parent, after limit ancestors, or when an exec ID repeats.
func Lineage(start Process, get func(ExecID) (Process, bool), limit int) []Process {
	var out []Process
	seen := map[ExecID]bool{start.ExecID: true}
	for cur := start; len(out) < limit && cur.Parent != "" && !seen[cur.Parent]; {
		parent, ok := get(cur.Parent)
		if !ok {
			break
		}
		seen[parent.ExecID] = true
		out = append(out, parent)
		cur = parent
	}
	return out
}

// FoldExecReplacements collapses consecutive in-place execve image replacements
// (where an ancestor's ReplacedBy equals the newer image's ExecID) in a
// nearest-first lineage slice, keeping the newest image of each OS process.
func FoldExecReplacements(lineage []Process) []Process {
	if len(lineage) <= 1 {
		return slices.Clone(lineage)
	}
	out := make([]Process, 0, len(lineage))
	prev := lineage[0]
	out = append(out, prev)
	for _, cur := range lineage[1:] {
		if cur.ReplacedBy != "" && cur.ReplacedBy == prev.ExecID {
			prev = cur
			continue
		}
		out = append(out, cur)
		prev = cur
	}
	return out
}

// TreeLimit is the most processes a container's tree holds: the most
// recently started ones.
const TreeLimit = 2000

// TreeNode is a process with the processes it started.
type TreeNode struct {
	Process  Process
	Children []TreeNode
}

// Tree is the process forest of a container, cut to the TreeLimit most
// recently started processes. A process whose parent was cut is a root.
type Tree struct {
	Roots []TreeNode
	// Truncated reports that the container had more processes than the tree
	// holds, so the oldest were left out.
	Truncated bool
}

// Forest arranges ps, one per exec ID, into trees. A process whose parent is
// empty or absent is a root. Roots and siblings are ordered by start time,
// ties by exec ID. Processes caught in a parent cycle are left out.
func Forest(ps []Process) []TreeNode {
	if len(ps) == 0 {
		return nil
	}
	known := make(map[ExecID]struct{}, len(ps))
	for i := range ps {
		known[ps[i].ExecID] = struct{}{}
	}
	children := make(map[ExecID][]int, len(ps)/2)
	var roots []int
	for i := range ps {
		p := &ps[i]
		if p.Parent == "" || p.Parent == p.ExecID {
			roots = append(roots, i)
			continue
		}
		if _, ok := known[p.Parent]; !ok {
			roots = append(roots, i)
			continue
		}
		children[p.Parent] = append(children[p.Parent], i)
	}
	done := make(map[ExecID]struct{}, len(ps))
	return buildForest(ps, roots, children, done)
}

func buildForest(ps []Process, idxs []int, children map[ExecID][]int, done map[ExecID]struct{}) []TreeNode {
	if len(idxs) == 0 {
		return nil
	}
	if len(idxs) > 1 {
		slices.SortFunc(idxs, func(a, b int) int {
			pa, pb := &ps[a], &ps[b]
			if !pa.Started.Equal(pb.Started) {
				if pa.Started.Before(pb.Started) {
					return -1
				}
				return 1
			}
			return cmp.Compare(pa.ExecID, pb.ExecID)
		})
	}
	nodes := make([]TreeNode, 0, len(idxs))
	for _, idx := range idxs {
		p := ps[idx]
		if _, seen := done[p.ExecID]; seen {
			continue
		}
		done[p.ExecID] = struct{}{}
		nodes = append(nodes, TreeNode{
			Process:  p,
			Children: buildForest(ps, children[p.ExecID], children, done),
		})
	}
	return nodes
}
