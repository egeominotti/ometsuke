// Package catalog defines read-only templates for curated TracingPolicies, packs and decision graphs.
package catalog

// PolicyTemplate describes one built-in monitor-first TracingPolicy from the catalog.
type PolicyTemplate struct {
	ID       string
	Name     string
	Title    string
	Category string
	Summary  string
	Mode     string
	YAML     string
}

// PolicyPack groups related monitor-first catalog policies into one curated starter profile.
type PolicyPack struct {
	ID        string
	Title     string
	Category  string
	Summary   string
	PolicyIDs []string
}

// GraphTemplate describes one built-in decision graph template from the catalog.
type GraphTemplate struct {
	ID               string
	Name             string
	Title            string
	Summary          string
	Revision         int
	RequiredPolicies []string
	MitreTechniques  []string
	YAML             string
}
