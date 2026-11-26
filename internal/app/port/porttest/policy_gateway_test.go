package porttest_test

import (
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"testing"
)

func TestFakePolicyGateway(t *testing.T) {
	a := porttest.NewAgent()
	lab := porttest.LabPolicies{Watch: "watch example", Enforce: "marker example"}
	s := porttest.NewPolicySchema()
	for _, tc := range []struct{ name, text, call, action string }{
		{porttest.LabWatch, lab.Watch, "tcp_connect", "Post"},
		{porttest.LabEnforce, lab.Enforce, "security_file_open", "Sigkill"},
	} {
		s.Accept(policy.Spec{Name: tc.name, Text: tc.text, Hooks: []policy.HookDecl{{Section: "kprobes", Call: tc.call}}, Actions: []string{tc.action}}, tc.text)
	}
	a.SetPolicySchema(s)
	porttest.RunFakePolicyGatewayContract(t, a, lab)
}
