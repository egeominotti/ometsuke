package cel

import (
	"strings"

	"cel.dev/cel-go/common/ast"
	"github.com/egeominotti/ometsuke/internal/app/port"
)

func storedInputs(tree *ast.AST) port.PredicateInputs {
	var inputs port.PredicateInputs
	for _, ident := range ast.MatchDescendants(ast.NavigateAST(tree), ast.KindMatcher(ast.IdentKind)) {
		name := ident.AsIdent()
		switch strings.TrimPrefix(name, ".") {
		case varContainer, varImage:
			inputs.Container = inputs.Container || !localIterator(ident, name)
		case varEntries:
			inputs.Entries = inputs.Entries || !localIterator(ident, name)
		}
	}
	return inputs
}

// A macro's iterator can shadow a global in its loop. The collection it
// iterates still resolves in the outer scope. Explicit globals keep their
// leading dot in the checked tree when a local has the same name.
func localIterator(node ast.NavigableExpr, name string) bool {
	for parent, ok := node.Parent(); ok; parent, ok = node.Parent() {
		if parent.Kind() == ast.ComprehensionKind {
			c := parent.AsComprehension()
			inLoop := node.ID() == c.LoopStep().ID() || node.ID() == c.LoopCondition().ID()
			if inLoop && (name == c.IterVar() || name == c.IterVar2()) {
				return true
			}
		}
		node = parent
	}
	return false
}
