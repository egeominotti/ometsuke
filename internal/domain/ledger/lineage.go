package ledger

import "sort"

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
	known := make(map[ExecID]bool, len(ps))
	for _, p := range ps {
		known[p.ExecID] = true
	}
	children := make(map[ExecID][]Process)
	var roots []Process
	for _, p := range ps {
		if p.Parent == "" || p.Parent == p.ExecID || !known[p.Parent] {
			roots = append(roots, p)
			continue
		}
		children[p.Parent] = append(children[p.Parent], p)
	}
	return build(roots, children, map[ExecID]bool{})
}

func build(ps []Process, children map[ExecID][]Process, done map[ExecID]bool) []TreeNode {
	sort.SliceStable(ps, func(i, j int) bool {
		if !ps[i].Started.Equal(ps[j].Started) {
			return ps[i].Started.Before(ps[j].Started)
		}
		return ps[i].ExecID < ps[j].ExecID
	})
	nodes := make([]TreeNode, 0, len(ps))
	for _, p := range ps {
		if done[p.ExecID] {
			continue
		}
		done[p.ExecID] = true
		nodes = append(nodes, TreeNode{Process: p, Children: build(children[p.ExecID], children, done)})
	}
	return nodes
}
