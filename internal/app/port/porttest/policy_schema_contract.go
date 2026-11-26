package porttest

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// SchemaExample is the text and expected meaning of a watch-mode fixture.
type SchemaExample struct {
	Text, Name, Call, Action string
}

// RunPolicySchemaContract checks the properties that a caller uses for load:
// meaning and original text survive validation, and the outgoing text still
// validates and requests monitor mode. Unreadable input cannot be loaded.
func RunPolicySchemaContract(t *testing.T, s port.PolicySchema, examples []SchemaExample) {
	t.Helper()
	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			in, ps := s.Parse(example.Text)
			if len(ps) > 0 || in.Text != example.Text || in.Name != example.Name ||
				!reflect.DeepEqual(in.Hooks, []policy.HookDecl{{Section: "kprobes", Call: example.Call}}) ||
				!reflect.DeepEqual(in.Actions, []string{example.Action}) {
				t.Fatalf("Parse = %+v, %+v", in, ps)
			}
			out, err := s.InWatch(example.Text)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(out, "policy-mode") != 1 || !strings.Contains(out, "monitor") {
				t.Fatalf("missing watch mode in %s", out)
			}
			again, ps := s.Parse(out)
			if len(ps) > 0 || again.Name != in.Name || !reflect.DeepEqual(again.Actions, in.Actions) {
				t.Errorf("outgoing policy = %+v, %+v", again, ps)
			}
		})
	}
	if spec, ps := s.Parse("{{{"); !reflect.DeepEqual(spec, policy.Spec{}) || len(ps) != 1 {
		t.Errorf("bad YAML = %+v, %+v", spec, ps)
	}
	if _, err := s.InWatch("{{{"); err == nil {
		t.Error("prepared unreadable text for load")
	}
}
