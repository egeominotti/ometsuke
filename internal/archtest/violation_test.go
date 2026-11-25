package archtest

import "testing"

// TestViolation pins the layer rules: same-layer imports are allowed,
// cross-layer and third-party imports are not.
func TestViolation(t *testing.T) {
	const m = modulePath + "/internal/"
	tests := []struct {
		name    string
		pkg     string
		imp     string
		wantBad bool
	}{
		{"domain imports stdlib", m + "domain/ledger", "fmt", false},
		{"domain imports domain", m + "domain/ledger", m + "domain/errs", false},
		{"domain imports itself (external test)", m + "domain/ledger", m + "domain/ledger", false},
		{"domain imports app", m + "domain/ledger", m + "app/port", true},
		{"domain imports adapter", m + "domain/ledger", m + "adapter/store", true},
		{"domain imports bootstrap", m + "domain/ledger", m + "bootstrap", true},
		{"domain imports third party", m + "domain/ledger", "github.com/x/y", true},

		{"app imports stdlib", m + "app/ingest", "context", false},
		{"app imports domain", m + "app/ingest", m + "domain/ledger", false},
		{"app imports app", m + "app/ingest", m + "app/port", false},
		{"app fake imports app", m + "app/apptest", m + "app", false},
		{"app imports adapter", m + "app/ingest", m + "adapter/store", true},
		{"app imports bootstrap", m + "app/ingest", m + "bootstrap", true},
		{"app imports third party", m + "app/ingest", "golang.org/x/sys", true},

		{"adapter imports own subtree", m + "adapter/store", m + "adapter/store/sub", false},
		{"adapter subpackage imports its adapter", m + "adapter/store/sub", m + "adapter/store", false},
		{"adapter imports shared", m + "adapter/store", m + "adapter/shared/clock", false},
		{"adapter imports other adapter", m + "adapter/store", m + "adapter/web", true},
		{"adapter imports app and domain", m + "adapter/store", m + "app/port", false},
		{"adapter imports third party", m + "adapter/store", "github.com/x/y", false},
		{"bootstrap imports third party", m + "bootstrap", "github.com/x/y", false},
		{"other package imports third party", m + "tools", "github.com/x/y", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := violation(tc.pkg, tc.imp)
			if (got != "") != tc.wantBad {
				t.Errorf("violation(%q, %q) = %q, want violation: %v", tc.pkg, tc.imp, got, tc.wantBad)
			}
		})
	}
}
