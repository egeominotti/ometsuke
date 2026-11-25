// Package graphfile reads decision graphs from YAML files: the format of
// docs/decision-graph.md section 3. It decodes strictly, an unknown key
// being an error that names its line and place (keys.go), and keeps the
// file's order of steps; what the file means
// is validated by decision.NewGraph, not here.
package graphfile

import (
	"fmt"
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// MaxFileBytes is the largest graph file read.
const MaxFileBytes = 256 << 10

type fileDoc struct {
	Graph    string    `yaml:"graph"`
	Revision int       `yaml:"revision"`
	About    string    `yaml:"about"`
	Judge    judgeDoc  `yaml:"judge"`
	Enter    enterDoc  `yaml:"enter"`
	Start    string    `yaml:"start"`
	Steps    yaml.Node `yaml:"steps"`
}

type judgeDoc struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type enterDoc struct {
	When   string        `yaml:"when"`
	Settle time.Duration `yaml:"settle"`
}

type stepDoc struct {
	Kind        string      `yaml:"kind"`
	Ask         string      `yaml:"ask"`
	Expr        string      `yaml:"expr"`
	Proposition string      `yaml:"proposition"`
	Evidence    evidenceDoc `yaml:"evidence"`
	NoAt        float64     `yaml:"no_at"`
	YesAt       float64     `yaml:"yes_at"`
	Yes         string      `yaml:"yes"`
	No          string      `yaml:"no"`
	Uncertain   string      `yaml:"uncertain"`
	Propose     string      `yaml:"propose"`
	Says        answersDoc  `yaml:"says"`
}

type evidenceDoc struct {
	Scope      string        `yaml:"scope"`
	Window     time.Duration `yaml:"window"`
	MaxEntries int           `yaml:"max_entries"`
}

// answersDoc is one text per answer; an answer left out is not set.
type answersDoc struct {
	Yes       string `yaml:"yes"`
	No        string `yaml:"no"`
	Uncertain string `yaml:"uncertain"`
}

func (a answersDoc) byAnswer() map[decision.Answer]string {
	m := map[decision.Answer]string{}
	for answer, text := range map[decision.Answer]string{decision.Yes: a.Yes, decision.No: a.No, decision.Uncertain: a.Uncertain} {
		if text != "" {
			m[answer] = text
		}
	}
	return m
}

// Parse reads the graph file name holds as data and validates it with
// decision.NewGraph. Each refusal is errs.ErrInvalid and names the file,
// and the step when one is at fault.
func Parse(name string, data []byte) (decision.Graph, error) {
	f, err := parse(data)
	if err != nil {
		return decision.Graph{}, fmt.Errorf("graph file %s: %w: %w", name, err, errs.ErrInvalid)
	}
	g, err := decision.NewGraph(f)
	if err != nil {
		return decision.Graph{}, fmt.Errorf("graph file %s: %w", name, err)
	}
	return g, nil
}

// parse decodes data into the fields of a graph.
func parse(data []byte) (decision.Fields, error) {
	if len(data) > MaxFileBytes {
		return decision.Fields{}, fmt.Errorf("it is %d bytes, more than %d", len(data), MaxFileBytes)
	}
	var root yaml.Node
	if err := yaml.Load(data, &root); err != nil {
		return decision.Fields{}, words(err)
	}
	if err := checkKeys(&root, fileShape, ""); err != nil {
		return decision.Fields{}, err
	}
	var doc fileDoc
	if err := root.Load(&doc, yaml.WithKnownFields()); err != nil {
		return decision.Fields{}, words(err)
	}
	steps, err := parseSteps(&doc.Steps)
	if err != nil {
		return decision.Fields{}, err
	}
	return decision.Fields{
		Name:     doc.Graph,
		About:    doc.About,
		Revision: doc.Revision,
		Judge:    decision.JudgePin{Name: doc.Judge.Name, Version: doc.Judge.Version},
		Enter:    doc.Enter.When,
		Settle:   doc.Enter.Settle,
		Start:    doc.Start,
		Steps:    steps,
	}, nil
}

// parseSteps decodes the steps mapping in the file's order.
func parseSteps(n *yaml.Node) ([]decision.Step, error) {
	if n.Kind == 0 {
		return nil, nil // no steps: NewGraph says so
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("line %d: steps is not a mapping of step names to steps", n.Line)
	}
	steps := make([]decision.Step, 0, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		if key.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("line %d: a step's name is not text", key.Line)
		}
		var d stepDoc
		if err := value.Load(&d, yaml.WithKnownFields()); err != nil {
			return nil, fmt.Errorf("step %q: %w", key.Value, words(err))
		}
		steps = append(steps, decision.Step{
			Name:        key.Value,
			Kind:        decision.Kind(d.Kind),
			Ask:         d.Ask,
			Expr:        d.Expr,
			Proposition: d.Proposition,
			Evidence: decision.Evidence{
				Scope:      decision.Scope(d.Evidence.Scope),
				Window:     d.Evidence.Window,
				MaxEntries: d.Evidence.MaxEntries,
			},
			Thresholds: decision.Thresholds{No: d.NoAt, Yes: d.YesAt},
			Propose:    d.Propose,
			Says:       d.Says.byAnswer(),
			Exits:      answersDoc{Yes: d.Yes, No: d.No, Uncertain: d.Uncertain}.byAnswer(),
		})
	}
	return steps, nil
}
