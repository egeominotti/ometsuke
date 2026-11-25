package apitypes_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// generated returns the values of the constants api.gen.go declares with the
// named type, so a value added to the contract is seen here without editing
// this test.
func generated(t *testing.T, typeName string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "api.gen.go", nil, 0)
	if err != nil {
		t.Fatalf("parse api.gen.go: %v", err)
	}
	var out []string
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			if id, ok := vs.Type.(*ast.Ident); !ok || id.Name != typeName {
				continue
			}
			for _, v := range vs.Values {
				s, err := strconv.Unquote(v.(*ast.BasicLit).Value)
				if err != nil {
					t.Fatalf("%s constant %s: %v", typeName, v.(*ast.BasicLit).Value, err)
				}
				out = append(out, s)
			}
		}
	}
	if len(out) == 0 {
		t.Fatalf("api.gen.go declares no %s constants", typeName)
	}
	return out
}

func TestEveryDomainValueHasAWireValue(t *testing.T) {
	for _, k := range ledger.AllKinds() {
		if got := apitypes.FromEntry(ledger.Entry{Kind: k}).Kind; !got.Valid() {
			t.Errorf("domain kind %q maps to %q, not a contract value", k, got)
		}
	}
	for _, s := range ledger.AllSeverities() {
		if got := apitypes.FromEntry(ledger.Entry{Severity: s}).Severity; !got.Valid() {
			t.Errorf("domain severity %v maps to %q, not a contract value", s, got)
		}
	}
	gaps := apitypes.FromEntry(ledger.Entry{Gaps: ledger.AllGaps()}).Gaps
	for i, got := range gaps {
		if !got.Valid() {
			t.Errorf("domain gap %q maps to %q, not a contract value", ledger.AllGaps()[i], got)
		}
	}
}

func TestEveryWireValueHasADomainValue(t *testing.T) {
	for _, v := range generated(t, "Kind") {
		kinds := []apitypes.Kind{apitypes.Kind(v)}
		q, err := apitypes.ToQuery(apitypes.ListEntriesParams{Kind: &kinds})
		if err != nil || !slices.Equal(q.Kinds, []ledger.Kind{ledger.Kind(v)}) {
			t.Errorf("contract kind %q maps to %v, %v; want the domain kind", v, q.Kinds, err)
		}
	}
	for _, v := range generated(t, "Severity") {
		sev := apitypes.Severity(v)
		q, err := apitypes.ToQuery(apitypes.ListEntriesParams{MinSeverity: &sev})
		if err != nil || q.MinSeverity.String() != v {
			t.Errorf("contract severity %q maps to %v, %v; want the domain severity", v, q.MinSeverity, err)
		}
	}
	for _, v := range generated(t, "Gap") {
		if !slices.Contains(ledger.AllGaps(), ledger.Gap(v)) {
			t.Errorf("contract gap %q is not a domain gap", v)
		}
	}
}
