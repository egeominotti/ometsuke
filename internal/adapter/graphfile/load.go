package graphfile

import (
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// loaded is a graph and the file it came from.
type loaded struct {
	file string
	g    decision.Graph
}

// Load reads the built-in graphs and then dir ("" for none); a file in dir
// replaces the built-in graph of the same name. It reads the files named
// *.yaml at the top of each, refuses two files of one place that declare
// the same graph, and compiles every expression with engine, failing with
// the file and the step. The graphs are returned in the order of their
// names. dir is opened as an os.Root, so no link leads out of it.
func Load(builtin fs.FS, dir string, engine port.ExpressionEngine) ([]decision.Graph, error) {
	graphs := map[string]loaded{}
	if builtin != nil {
		set, err := readSet(builtin, func(n string) string { return "built-in " + n })
		if err != nil {
			return nil, err
		}
		graphs = set
	}
	if dir != "" {
		root, err := os.OpenRoot(dir)
		if err != nil {
			return nil, fmt.Errorf("graphs directory: %w", err)
		}
		defer root.Close()
		set, err := readSet(root.FS(), func(n string) string { return filepath.Join(dir, n) })
		if err != nil {
			return nil, err
		}
		maps.Copy(graphs, set)
	}
	out := slices.SortedFunc(maps.Values(graphs), func(a, b loaded) int { return cmp.Compare(a.g.Name(), b.g.Name()) })
	gs := make([]decision.Graph, len(out))
	for i, l := range out {
		if err := compileAll(l, engine); err != nil {
			return nil, err
		}
		gs[i] = l.g
	}
	return gs, nil
}

// readSet parses the *.yaml files at the top of fsys, labelled by label
// in errors.
func readSet(fsys fs.FS, label func(string) string) (map[string]loaded, error) {
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", label("*.yaml"), err)
	}
	slices.Sort(names)
	set := make(map[string]loaded, len(names))
	for _, n := range names {
		file := label(n)
		data, err := readFile(fsys, n)
		if err != nil {
			return nil, fmt.Errorf("graph file %s: %w", file, err)
		}
		g, err := Parse(file, data)
		if err != nil {
			return nil, err
		}
		if prev, dup := set[g.Name()]; dup {
			return nil, fmt.Errorf("graph files %s and %s both declare graph %q: %w", prev.file, file, g.Name(), errs.ErrInvalid)
		}
		set[g.Name()] = loaded{file: file, g: g}
	}
	return set, nil
}

// readFile reads the regular file n, at most MaxFileBytes and one more, so
// that Parse can refuse a file too large.
func readFile(fsys fs.FS, n string) ([]byte, error) {
	f, err := fsys.Open(n)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil {
		return nil, err
	} else if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("it is not a regular file: %w", errs.ErrInvalid)
	}
	return io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
}

// compileAll compiles the graph's condition to enter and the expression of
// each of its read and check steps.
func compileAll(l loaded, engine port.ExpressionEngine) error {
	if _, err := engine.Compile(l.g.Enter()); err != nil {
		return fmt.Errorf("graph file %s, enter: %w", l.file, err)
	}
	for _, s := range l.g.Steps() {
		if s.Kind != decision.KindRead && s.Kind != decision.KindCheck {
			continue
		}
		if _, err := engine.Compile(s.Expr); err != nil {
			return fmt.Errorf("graph file %s, step %q: %w", l.file, s.Name, err)
		}
	}
	return nil
}
