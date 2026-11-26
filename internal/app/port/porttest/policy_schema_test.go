package porttest_test

import (
	"os"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestFakePolicySchema(t *testing.T) {
	data, err := os.ReadFile("../../../../testdata/policies/ometsuke-lab-watch.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	s := porttest.NewPolicySchema()
	s.Accept(policy.Spec{Name: "ometsuke-lab-watch", Text: text, Hooks: []policy.HookDecl{{Section: "kprobes", Call: "tcp_connect"}}, Actions: []string{"Post"}}, text)
	porttest.RunPolicySchemaContract(t, s, []porttest.SchemaExample{{Text: text, Name: "ometsuke-lab-watch", Call: "tcp_connect", Action: "Post"}})
}
