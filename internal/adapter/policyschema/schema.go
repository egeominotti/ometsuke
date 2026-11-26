// Package policyschema validates cluster-scoped TracingPolicy documents
// against Tetragon's pinned schema and prepares them for a watch-mode load.
package policyschema

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v4"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

//go:embed schema/tracingpolicy-cilium.io.json
var upstream []byte

const maxBytes = 256 << 10

var policyName = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,61}[a-z0-9])?$`)

var compiled = sync.OnceValue(func() *jsonschema.Schema {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(upstream))
	if err != nil {
		panic(err)
	}
	c := jsonschema.NewCompiler()
	c.AssertVocabs()
	c.RegisterVocabulary(schemaVocabulary())
	const name = "urn:ometsuke:tracingpolicy:v1.8.0"
	if err := c.AddResource(name, doc); err != nil {
		panic(err)
	}
	return c.MustCompile(name)
})

type Schema struct{ schema *jsonschema.Schema }

var _ port.PolicySchema = (*Schema)(nil)

func New() *Schema { return &Schema{schema: compiled()} }

func (s *Schema) Parse(text string) (policy.Spec, []policy.Problem) {
	_, spec, ps := s.read(text)
	return spec, ps
}

func (s *Schema) read(text string) (map[string]any, policy.Spec, []policy.Problem) {
	fail := func(path, msg string) (map[string]any, policy.Spec, []policy.Problem) {
		return nil, policy.Spec{}, []policy.Problem{{Path: path, Message: msg}}
	}
	if len(text) > maxBytes {
		return fail("", "A policy may contain at most 256 KiB.")
	}
	var doc map[string]any
	dec := yaml.NewDecoder(strings.NewReader(text))
	if err := dec.Decode(&doc); err != nil {
		return fail("", "Could not read the YAML: "+err.Error())
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return fail("", "A policy must contain exactly one document.")
	}
	switch doc["kind"] {
	case "TracingPolicy":
	case "TracingPolicyNamespaced":
		return fail("/kind", "TracingPolicyNamespaced needs Kubernetes.")
	default:
		return fail("/kind", "Expected a TracingPolicy.")
	}
	if err := s.schema.Validate(doc); err != nil {
		var validation *jsonschema.ValidationError
		if !errors.As(err, &validation) {
			return fail("", err.Error())
		}
		spec, _ := describe(doc, text)
		return doc, spec, schemaProblems(validation)
	}
	spec, ps := describe(doc, text)
	return doc, spec, ps
}

func schemaProblems(e *jsonschema.ValidationError) []policy.Problem {
	var problems []policy.Problem
	var visit func(*jsonschema.ValidationError)
	visit = func(e *jsonschema.ValidationError) {
		if len(e.Causes) > 0 {
			for _, cause := range e.Causes {
				visit(cause)
			}
			return
		}
		out := e.BasicOutput()
		msg := e.Error()
		if out.Error != nil {
			msg = out.Error.String()
		}
		problems = append(problems, policy.Problem{Path: out.InstanceLocation, Message: msg})
	}
	visit(e)
	slices.SortFunc(problems, func(a, b policy.Problem) int {
		if d := strings.Compare(a.Path, b.Path); d != 0 {
			return d
		}
		return strings.Compare(a.Message, b.Message)
	})
	return problems
}

func (s *Schema) InWatch(text string) (string, error) {
	doc, _, ps := s.read(text)
	if len(ps) > 0 {
		return "", fmt.Errorf("%s: %s", ps[0].Path, ps[0].Message)
	}
	spec := object(doc["spec"])
	options := slices.DeleteFunc(array(spec["options"]), func(o any) bool { return object(o)["name"] == "policy-mode" })
	spec["options"] = append(options, map[string]any{"name": "policy-mode", "value": "monitor"})
	result, err := yaml.Marshal(doc)
	return string(result), err
}
