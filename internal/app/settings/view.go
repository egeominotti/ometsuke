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
	f      Facts
	conn   func() health.Connection
	today  func(context.Context) (budget.Day, error)
	graphs func() []decide.GraphState
}

func New(f Facts, conn func() health.Connection, today func(context.Context) (budget.Day, error), graphs func() []decide.GraphState) *Service {
	return &Service{f: f, conn: conn, today: today, graphs: graphs}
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
	f := s.f
	j := judgment(graphs, f.WhenBudgetOut)
	if s.today != nil {
		if day, err := s.today(ctx); err == nil {
			j.BudgetPercent = day.Percent()
		}
	}
	return View{
		Links: []Link{
			tetragon(f, c), docker(f),
			judge("jev", "jev", f.JevURL, f.JevKeyFrom, "TYPESAFE_API_KEY", f.ActiveJudge, graphs),
			judge("Liquid AI", "liquid", f.LiquidURL, f.LiquidKeyFrom, "LIQUID_API_KEY", f.ActiveJudge, graphs),
			model(f), agents(f),
		},
		LinksNote: linksNote,
		Judgment:  j,
		Access:    access(f),
	}
}
