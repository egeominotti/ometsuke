package apitypes_test

import (
	"encoding/json"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"strings"
	"testing"
)

func TestEmptyPolicyListsAreArraysAndWarningsAreOptional(t *testing.T) {
	v := apitypes.FromPolicy(policies.PolicyView{})
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"hooks":[]`, `"proof":[]`, `"rows":[]`} {
		if !strings.Contains(string(b), field) {
			t.Errorf("missing %s in %s", field, b)
		}
	}
	for _, v := range []any{v, apitypes.FromPreview(policies.EnforceView{})} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"why_not"`) || strings.Contains(string(b), `"warning"`) {
			t.Errorf("unexpected optional fields: %s", b)
		}
	}
}
