// Package app declares the small interfaces the driving adapters (HTTP, MCP)
// depend on, so they never import a use case directly.
package app

import (
	"context"
	"io"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/settings"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

// LedgerReader reads entries and process trees.
type LedgerReader interface {
	// Entries returns the page of entries the query selects.
	Entries(ctx context.Context, q ledger.Query) (ledger.Page, error)
	// Entry returns one entry with its process, container and lineage, or
	// errs.ErrNotFound.
	Entry(ctx context.Context, id ledger.EntryID) (ledger.Detail, error)
	// Tree returns the process forest of a container, at most
	// ledger.TreeLimit processes.
	Tree(ctx context.Context, id ledger.ContainerID) (ledger.Tree, error)
}

// Viewer answers the ledger's read questions.
type Viewer interface {
	LedgerReader
	// Containers returns the containers the ledger has seen: the named ones
	// first by name, then the unnamed by ID.
	Containers(ctx context.Context) ([]ledger.Container, error)
	// Density counts the entries of a window by bucket and severity. The
	// window ends at the end of the bucket that holds the newest entry, or
	// now when the ledger is empty. A zero window or bucket count means the
	// default; an unusable one is errs.ErrInvalid.
	Density(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error)
	// DensityNow counts the current window even when the ledger is idle.
	DensityNow(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error)
}

// Feed hands out live subscriptions to new entries.
type Feed interface {
	Subscribe() live.Subscription
}

// AgentControl is the connection to the Tetragon agent, as the first run
// screen and the top bar see it.
type AgentControl interface {
	// State returns where the connection stands.
	State() health.Connection
	// Connect opens the agent at socket and keeps the socket for the next
	// start. It is errs.ErrInvalid for an address that is not a socket,
	// errs.ErrConflict while replaying or when -tetragon set the socket, and
	// the dialer's errs.ErrUnavailable when the socket cannot be opened.
	Connect(ctx context.Context, socket string) error
}

// HealthReader reads the health report.
type HealthReader interface {
	// Report returns the Health screen: errs.NotConfigured without an agent
	// and while replaying.
	Report(ctx context.Context) (healths.Report, error)
}

// Health answers how the connection to Tetragon is doing.
type Health interface {
	HealthReader
	// Status returns the top bar's readings; it never fails.
	Status(ctx context.Context) healths.Instruments
	// Overview returns Health's clause of the overview's sentence.
	Overview(ctx context.Context) healths.Clause
}

// AuditReader reads a bounded page of audit rows.
type AuditReader interface {
	// Rows returns 1 to audits.MaxRows rows, newest first; listAudit asks
	// for audits.MaxRows. Another limit is errs.ErrInvalid.
	Rows(ctx context.Context, limit int) ([]audits.Row, error)
}

// Audit reads the audit log; nothing here writes to it.
type Audit interface {
	AuditReader
	// Export writes every record to w, oldest first, one JSON object per
	// line.
	Export(ctx context.Context, w io.Writer) error
}

// PolicyReader reads the policy catalog and validates text locally.
type PolicyReader interface {
	View(context.Context) (policies.ListView, error)
	Validate(text string) (string, []policy.Problem)
}

// Policies presents the policy catalog and records changes sealed by the operator.
type Policies interface {
	PolicyReader
	Overview(context.Context) (policies.Overview, error)
	Policy(ctx context.Context, name string) (policies.PolicyView, error)
	EnforcePreview(ctx context.Context, name string) (policies.EnforceView, error)
	Operator() string
	Load(ctx context.Context, text, reason string) (string, error)
	Enforce(ctx context.Context, name, reason, confirm string) error
	Watch(ctx context.Context, name, reason, confirm string) error
}

// CaseReader reads a case or the current decisions list.
type CaseReader interface {
	List(context.Context) (cases.Decisions, error)
	Case(context.Context, int) (cases.Detail, error)
}

// Desk reads decision cases and records operator questions and seals.
type Desk interface {
	CaseReader
	Overview(context.Context) (cases.Overview, error)
	Seal(context.Context, int, audit.Verdict, string) error
	Ask(context.Context, int, string) (cases.Answer, error)
	DraftPolicy(context.Context, int) (cases.PolicyDraft, error)
	EntryInsight(context.Context, ledger.EntryID) (cases.EntryView, error)
	ProcessInsight(context.Context, ledger.ExecID) (cases.ProcessView, error)
}

// Proposals manages non-enforcing agent policy drafts and case recommendations.
type Proposals interface {
	ProposePolicy(ctx context.Context, agentName, yamlText, reason string) (proposal.PolicyDraft, []policy.Problem, error)
	RecommendCase(ctx context.Context, agentName string, caseID int, verdict proposal.Verdict, summary string) (proposal.CaseRecommendation, error)
	ListPolicyDrafts(ctx context.Context) ([]proposal.PolicyDraft, error)
	GetPolicyDraft(ctx context.Context, name string) (proposal.PolicyDraft, error)
	ListCaseRecommendations(ctx context.Context, caseID int) ([]proposal.CaseRecommendation, error)
}

// Graphs reads a loaded graph revision, replays/compares candidates, and seals edits.
type Graphs interface {
	View(context.Context, string) (decide.GraphView, error)
	Replay(context.Context, string) (decide.Replay, error)
	Compare(context.Context, decide.CompareRequest) (decide.CompareResult, error)
	Source(context.Context, string) (decide.GraphSource, error)
	ValidateYAML(context.Context, string) decide.GraphValidation
	SaveGraph(ctx context.Context, name, yamlText, reason string) (decide.SaveGraphResult, error)
}

// Settings reads the configuration in force and the sources of credentials.
type Settings interface {
	View(context.Context) settings.View
}
