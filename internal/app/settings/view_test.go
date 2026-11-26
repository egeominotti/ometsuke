package settings_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/app/settings"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestLinksUseRuntimeStateAndCredentialSources(t *testing.T) {
	f := settings.Facts{Listen: "127.0.0.1:7070", Docker: "unix:///run/docker.sock", ActiveJudge: "jev",
		JevURL: "https://api.typesafe.ai", JevKeyFrom: "the environment (TYPESAFE_API_KEY)",
		LiquidURL: "https://api.liquid.ai", LiquidKeyFrom: "the config file /tmp/settings.env",
		ModelProvider: "anthropic", ModelURL: "https://api.anthropic.com", Model: "example", ModelFormat: "schema", MCP: true}
	c := health.Connection{State: health.ConnConnected, Socket: "unix:///run/current.sock"}
	s := settings.New(f, func() health.Connection { return c }, nil, nil)
	v := s.View(t.Context())
	if v.Links[0].Address != c.Socket || v.Links[0].State != "connected" || v.Links[0].Tone != "success" {
		t.Fatalf("agent = %+v", v.Links[0])
	}
	if v.Links[1].State != "not found" || !strings.Contains(v.Links[1].Address, "not found at start; start Ometsuke again once Docker runs") {
		t.Fatalf("Docker = %+v", v.Links[1])
	}
	if v.Links[2].State != "in use" || !strings.Contains(v.Links[2].Address, f.JevKeyFrom) ||
		v.Links[3].State != "not in use" || !strings.Contains(v.Links[3].Address, "model: none pinned") {
		t.Fatalf("judges = %+v", v.Links[2:4])
	}
	if v.Links[4].State != "not configured" || !strings.Contains(v.Links[4].Address, "anthropic, model example, format schema, key not set") ||
		v.Links[5].State != "on" || v.Links[5].Address != "http://127.0.0.1:7070/mcp" {
		t.Fatalf("model and MCP = %+v", v.Links[4:])
	}
	c.State = health.ConnReconnecting
	if got := s.View(t.Context()).Links[0]; got.State != "reconnecting" || got.Tone != "warning" {
		t.Fatalf("reconnecting = %+v", got)
	}
}

func TestJudgmentReadsTheGraphAndTodaysBudget(t *testing.T) {
	g, err := decision.NewGraph(decision.Fields{
		Name: "settings-test", Revision: 1, Enter: "true", Start: "where", Judge: decision.JudgePin{Name: "jev", Version: "jev-1.14.0"},
		Steps: []decision.Step{
			{Name: "where", Kind: decision.KindJudged, Proposition: "The path is expected", Thresholds: decision.Thresholds{No: 0.15, Yes: 0.85},
				Evidence: decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 10},
				Exits:    map[decision.Answer]string{decision.Yes: "check", decision.No: "review", decision.Uncertain: "review"}},
			{Name: "check", Kind: decision.KindCheck, Expr: "route_confidence >= 0.90", Exits: map[decision.Answer]string{decision.Yes: "review", decision.No: "review"}},
			{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := settings.New(settings.Facts{WhenBudgetOut: "record"}, nil, func(context.Context) (budget.Day, error) {
		return budget.Day{Cap: 1_000_000, Spent: 120_000}, nil
	}, func() []decide.GraphState { return []decide.GraphState{{Graph: g}} })
	j := s.View(t.Context()).Judgment
	if j.Low != "0.15" || j.High != "0.85" || j.Cut != "0.90" || j.BudgetPercent != 12 || j.WhenOut[0].Selected || !j.WhenOut[1].Selected {
		t.Fatalf("judgment = %+v", j)
	}
	j = settings.New(settings.Facts{}, nil, nil, nil).View(t.Context()).Judgment
	if j.Low != "none" || j.High != "none" || j.Cut != "none" || !j.WhenOut[0].Selected || j.WhenOut[1].Selected {
		t.Fatalf("unconfigured judgment = %+v", j)
	}
}

func TestReplayAndDockerSelectionAppearAsTheyWereWired(t *testing.T) {
	for _, tc := range []struct {
		name       string
		replay     bool
		available  bool
		wantAgent  string
		wantDocker string
	}{
		{"offline", false, false, "not connected", "not found"},
		{"available", false, true, "not connected", "in use"},
		{"replay", true, false, "replaying a recording", "off"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := settings.New(settings.Facts{Replaying: tc.replay, Docker: "unix:///run/docker.sock", DockerAvailable: tc.available}, nil, nil, nil).View(t.Context())
			if v.Links[0].State != tc.wantAgent || v.Links[1].State != tc.wantDocker {
				t.Fatalf("links = %+v", v.Links[:2])
			}
		})
	}
}
