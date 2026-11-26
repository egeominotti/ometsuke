// Package settings projects the running configuration without credentials.
package settings

import (
	"context"
	"slices"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Facts comes from startup configuration and the adapters actually selected.
// A credential is represented solely by where it came from.
type Facts struct {
	Listen, Operator, ConfigFile, DataDir, PoliciesDir, GraphsDir string
	Socket                                                        string
	SocketFromFlag, Replaying                                     bool
	Docker, MetricsURL                                            string
	DockerAvailable                                               bool
	ActiveJudge                                                   string
	JevURL, JevKeyFrom, LiquidURL, LiquidKeyFrom                  string
	ModelProvider, ModelURL, Model, ModelFormat, ModelKeyFrom     string
	ModelEnabled                                                  bool
	WhenBudgetOut                                                 string
	MCP                                                           bool
}

type Link struct{ Name, Role, Address, State, Tone string }
type BudgetChoice struct {
	Label    string
	Selected bool
}
type Judgment struct {
	Low, High, Cut, Note string
	BudgetPercent        int
	WhenOut              []BudgetChoice
	WhenOutNote          string
}
type AccessRow struct {
	Label, Value string
	Mono         bool
}
type Redact struct {
	Checked     bool
	Label, Note string
}
type Access struct {
	Rows   []AccessRow
	Redact Redact
}
type View struct {
	Links     []Link
	LinksNote string
	Judgment  Judgment
	Access    Access
}

type Service struct {
	facts  func() Facts
	conn   func() health.Connection
	today  func(context.Context) (budget.Day, error)
	graphs func() []decide.GraphState
}

func New(f Facts, conn func() health.Connection, today func(context.Context) (budget.Day, error), graphs func() []decide.GraphState) *Service {
	return NewLive(func() Facts { return f }, conn, today, graphs)
}

func NewLive(facts func() Facts, conn func() health.Connection, today func(context.Context) (budget.Day, error), graphs func() []decide.GraphState) *Service {
	return &Service{facts: facts, conn: conn, today: today, graphs: graphs}
}

func (s *Service) View(ctx context.Context) View {
	var c health.Connection
	if s.conn != nil {
		c = s.conn()
	}
	var graphs []decide.GraphState
	if s.graphs != nil {
		graphs = slices.SortedFunc(slices.Values(s.graphs()), func(a, b decide.GraphState) int {
			return strings.Compare(a.Graph.Name(), b.Graph.Name())
		})
	}
	f := s.facts()
	j := judgment(graphs, f.WhenBudgetOut)
	if s.today != nil {
		if day, err := s.today(ctx); err == nil {
			j.BudgetPercent = day.Percent()
		}
	}
	return View{
		Links: []Link{
			tetragon(f, c), docker(f),
			judge("jev", "jev", f.JevURL, f.JevKeyFrom, f.ActiveJudge, graphs),
			judge("Liquid AI", "liquid", f.LiquidURL, f.LiquidKeyFrom, f.ActiveJudge, graphs),
			model(f), agents(f),
		},
		LinksNote: linksNote,
		Judgment:  j,
		Access:    access(f),
	}
}
