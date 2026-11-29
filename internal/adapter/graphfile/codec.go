package graphfile

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"go.yaml.in/yaml/v4"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

var validGraphFile = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Codec implements port.GraphCodec for decision graph YAML files.
type Codec struct{}

var _ port.GraphCodec = Codec{}

func (Codec) Parse(name string, data []byte) (decision.Graph, error) {
	return Parse(name, data)
}

// Format serializes g into deterministic, strictly parseable YAML keeping step order.
func (Codec) Format(g decision.Graph) (string, error) {
	stepsNode := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, s := range g.Steps() {
		d := stepDoc{
			Kind:        string(s.Kind),
			Ask:         s.Ask,
			Expr:        s.Expr,
			Proposition: s.Proposition,
			Propose:     s.Propose,
			Yes:         s.Exits[decision.Yes],
			No:          s.Exits[decision.No],
			Uncertain:   s.Exits[decision.Uncertain],
			Says: answersDoc{
				Yes:       s.Says[decision.Yes],
				No:        s.Says[decision.No],
				Uncertain: s.Says[decision.Uncertain],
			},
		}
		if s.Kind == decision.KindJudged {
			d.NoAt = s.Thresholds.No
			d.YesAt = s.Thresholds.Yes
			d.Evidence = evidenceDoc{
				Scope:      string(s.Evidence.Scope),
				Window:     s.Evidence.Window,
				MaxEntries: s.Evidence.MaxEntries,
			}
		} else if s.Kind == decision.KindInvestigated {
			d.Evidence = evidenceDoc{
				Scope:      string(s.Evidence.Scope),
				Window:     s.Evidence.Window,
				MaxEntries: s.Evidence.MaxEntries,
			}
		}
		valNode, err := encodeStepNode(d)
		if err != nil {
			return "", fmt.Errorf("encode step %q: %w", s.Name, err)
		}
		stepsNode.Content = append(stepsNode.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s.Name},
			valNode,
		)
	}
	root := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	appendKV(root, "graph", g.Name())
	appendIntKV(root, "revision", g.Revision())
	if g.About() != "" {
		appendKV(root, "about", g.About())
	}
	if pin := g.Judge(); pin.Name != "" || pin.Version != "" {
		jNode := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		appendKV(jNode, "name", pin.Name)
		appendKV(jNode, "version", pin.Version)
		appendNodeKV(root, "judge", jNode)
	}
	eNode := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	appendKV(eNode, "when", g.Enter())
	if g.Settle() > 0 {
		appendKV(eNode, "settle", g.Settle().String())
	}
	appendNodeKV(root, "enter", eNode)
	appendKV(root, "start", g.Start())
	appendNodeKV(root, "steps", stepsNode)

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return "", err
	}
	if err := enc.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func encodeStepNode(d stepDoc) (*yaml.Node, error) {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	appendKV(m, "kind", d.Kind)
	if d.Ask != "" {
		appendKV(m, "ask", d.Ask)
	}
	if d.Expr != "" {
		appendKV(m, "expr", d.Expr)
	}
	if d.Proposition != "" {
		appendKV(m, "proposition", d.Proposition)
	}
	if d.Evidence.Scope != "" {
		ev := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		appendKV(ev, "scope", d.Evidence.Scope)
		appendKV(ev, "window", d.Evidence.Window.String())
		appendIntKV(ev, "max_entries", d.Evidence.MaxEntries)
		appendNodeKV(m, "evidence", ev)
	}
	if d.Kind == string(decision.KindJudged) {
		appendFloatKV(m, "no_at", d.NoAt)
		appendFloatKV(m, "yes_at", d.YesAt)
	}
	if d.Propose != "" {
		appendKV(m, "propose", d.Propose)
	}
	if d.Yes != "" {
		appendKV(m, "yes", d.Yes)
	}
	if d.No != "" {
		appendKV(m, "no", d.No)
	}
	if d.Uncertain != "" {
		appendKV(m, "uncertain", d.Uncertain)
	}
	if d.Says.Yes != "" || d.Says.No != "" || d.Says.Uncertain != "" {
		sn := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if d.Says.Yes != "" {
			appendKV(sn, "yes", d.Says.Yes)
		}
		if d.Says.No != "" {
			appendKV(sn, "no", d.Says.No)
		}
		if d.Says.Uncertain != "" {
			appendKV(sn, "uncertain", d.Says.Uncertain)
		}
		appendNodeKV(m, "says", sn)
	}
	return m, nil
}

func appendKV(m *yaml.Node, k, v string) {
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v},
	)
}

func appendIntKV(m *yaml.Node, k string, v int) {
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: fmt.Sprintf("%d", v)},
	)
}

func appendFloatKV(m *yaml.Node, k string, v float64) {
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: fmt.Sprintf("%g", v)},
	)
}

func appendNodeKV(m *yaml.Node, k string, v *yaml.Node) {
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
		v,
	)
}

// DirWriter persists validated graph YAML files atomically with owner-only
// permissions inside a configured directory.
type DirWriter struct {
	dir string
}

var _ port.GraphWriter = (*DirWriter)(nil)

func NewDirWriter(dir string) *DirWriter { return &DirWriter{dir: dir} }

func (w *DirWriter) Write(name, yamlText string) error {
	if !validGraphFile.MatchString(name) {
		return errs.Invalid("Invalid graph name", fmt.Sprintf("Graph name %q is not safe for storage.", name))
	}
	if err := os.MkdirAll(w.dir, 0o700); err != nil {
		return fmt.Errorf("create graphs directory: %w", err)
	}
	target := filepath.Join(w.dir, name+".yaml")
	tmp, err := os.CreateTemp(w.dir, name+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp graph file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(yamlText); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return fmt.Errorf("replace graph file: %w", err)
	}
	cleanup = false
	return nil
}
