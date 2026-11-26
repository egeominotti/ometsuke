package ledger

// Related finds the process's session tree without crossing a container
// boundary or following malformed parent links forever.
func Related(ps []Process, of ExecID) map[ExecID]bool {
	byID := make(map[ExecID]Process, len(ps))
	for _, p := range ps {
		byID[p.ExecID] = p
	}
	p, known := byID[of]
	if !known {
		return map[ExecID]bool{of: true}
	}
	top := of
	c := p.Container
	seen := map[ExecID]bool{of: true}
	for {
		parent := byID[top].Parent
		p, ok := byID[parent]
		if parent == "" || !ok || p.Container != c || seen[parent] {
			break
		}
		top = parent
		seen[parent] = true
	}
	children := make(map[ExecID][]ExecID)
	for _, p := range ps {
		if p.Container == c {
			children[p.Parent] = append(children[p.Parent], p.ExecID)
		}
	}
	related := map[ExecID]bool{top: true}
	stack := []ExecID{top}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, child := range children[id] {
			if !related[child] {
				related[child] = true
				stack = append(stack, child)
			}
		}
	}
	return related
}
