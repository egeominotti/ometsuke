// Package catalog defines read-only templates for curated TracingPolicies and decision graphs.
package catalog

// PolicyTemplate describes one built-in monitor-first TracingPolicy from the catalog.
type PolicyTemplate struct {
	ID      string
	Name    string
	Title   string
	Summary string
	Mode    string
	YAML    string
}

// GraphTemplate describes one built-in decision graph template from the catalog.
type GraphTemplate struct {
	ID       string
	Name     string
	Title    string
	Summary  string
	Revision int
	YAML     string
}
