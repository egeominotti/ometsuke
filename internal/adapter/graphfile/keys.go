package graphfile

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v4"
)

// shape is the keys a mapping of the file may hold. A key whose shape is
// nil holds a value that is not checked here; each names, for a key that
// maps names to steps, the shape of every value.
type shape struct {
	keys map[string]*shape
	each *shape
	// label says where the mapping is, with %s for the step's name.
	label string
}

var (
	stepShape = &shape{label: "in step %q", keys: map[string]*shape{
		"kind": nil, "ask": nil, "expr": nil, "proposition": nil,
		"evidence": {label: "in evidence of step %q", keys: map[string]*shape{"scope": nil, "window": nil, "max_entries": nil}},
		"no_at":    nil, "yes_at": nil, "yes": nil, "no": nil, "uncertain": nil, "propose": nil,
		"says": {label: "in says of step %q", keys: map[string]*shape{"yes": nil, "no": nil, "uncertain": nil}},
	}}
	fileShape = &shape{label: "at the top level", keys: map[string]*shape{
		"graph": nil, "revision": nil, "about": nil,
		"judge": {label: "in judge", keys: map[string]*shape{"name": nil, "version": nil}},
		"enter": {label: "in enter", keys: map[string]*shape{"when": nil, "settle": nil}},
		"start": nil,
		"steps": {each: stepShape},
	}}
)

// checkKeys refuses the first key of n, in the file's order, that s does
// not know, naming its line and where it is. step is the step n is in.
func checkKeys(n *yaml.Node, s *shape, step string) error {
	for n.Kind == yaml.DocumentNode && len(n.Content) == 1 {
		n = n.Content[0]
	}
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	if n.Kind != yaml.MappingNode {
		return nil // not a mapping: decoding says what is wrong
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		if s.each != nil {
			if err := checkKeys(value, s.each, key.Value); err != nil {
				return err
			}
			continue
		}
		child, known := s.keys[key.Value]
		if !known {
			where := s.label
			if strings.Contains(where, "%q") {
				where = fmt.Sprintf(where, step)
			}
			return fmt.Errorf("line %d: unknown key %q %s", key.Line, key.Value, where)
		}
		if child != nil {
			if err := checkKeys(value, child, step); err != nil {
				return err
			}
		}
	}
	return nil
}

// wantOf words what a Go type a value is decoded into takes.
var wantOf = map[string]string{
	"int":           "a whole number",
	"float64":       "a number",
	"string":        "text",
	"time.Duration": "a duration such as 3s",
}

// words turns an error of the yaml package into one that names the line
// and the trouble, without the package's own prefixes or Go type names.
func words(err error) error {
	if many, ok := errors.AsType[*yaml.LoadErrors](err); ok && len(many.Errors) > 0 {
		parts := make([]string, len(many.Errors))
		for i, e := range many.Errors {
			parts[i] = loadWords(e)
		}
		return errors.New(strings.Join(parts, "; "))
	}
	if one, ok := errors.AsType[*yaml.LoadError](err); ok {
		return errors.New(loadWords(one))
	}
	return errors.New(strings.TrimPrefix(err.Error(), "yaml: "))
}

func loadWords(e *yaml.LoadError) string {
	msg := strings.TrimPrefix(e.Message, "yaml: ")
	if _, into, ok := strings.Cut(msg, " into "); ok && strings.HasPrefix(msg, "cannot construct") {
		want, known := wantOf[into]
		if !known {
			want = "the kind of value this key takes"
		}
		msg = "the value is not " + want
	}
	if e.Mark.Line < 1 {
		return msg // no place in the file: an empty file, say
	}
	return fmt.Sprintf("line %d: %s", e.Mark.Line, msg)
}
