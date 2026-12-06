package apitypes

import (
	"github.com/egeominotti/ometsuke/internal/app/decide"
)

func FromGraphs(v decide.GraphView) Graphs {
	q, a := v.Question, v.Answers
	return Graphs{Topology: fromTopology(v.Topology), Intro: v.Intro, Graphs: mapped(v.Graphs, func(t decide.Tab) GraphTab {
		return GraphTab{Name: t.Name, To: t.To, Note: t.Note, Selected: t.Selected}
	}),
		Steps: mapped(v.Steps, func(s decide.DrawnStep) GraphStep {
			return GraphStep{Kind: s.Kind, Rule: s.Rule, Question: s.Question, Action: s.Action, Selected: s.Selected, Onward: s.Onward, Exits: mapped(s.Exits, func(e decide.Exit) GraphExit { return GraphExit{When: e.When, Then: e.Then} })}
		}),
		Question: GraphQuestion{Title: q.Title, Judge: q.Judge, Judges: append([]string{}, q.Judges...), JudgeNote: q.JudgeNote, Proposition: q.Proposition, Low: q.Low, High: q.High, Between: q.Between},
		Answers: GraphAnswers{Title: a.Title, Note: a.Note, Reached: a.Reached, BarLabel: a.BarLabel, Parts: mapped(a.Parts, func(p decide.AnswerPart) GraphAnswerPart {
			return GraphAnswerPart{Label: p.Label, Value: p.Value, Tone: AnswerPartTone(p.Tone)}
		})}}
}

func fromTopology(t *decide.Topology) *GraphTopology {
	if t == nil {
		return nil
	}
	view := &GraphTopology{Name: t.Name, Revision: t.Revision, Enter: t.Enter, Start: t.Start,
		Nodes: mapped(t.Nodes, func(n decide.GraphNode) GraphNode {
			return GraphNode{ID: n.ID, Kind: GraphNodeKind(n.Kind), Label: n.Label, Rule: n.Rule}
		}),
		Edges: mapped(t.Edges, func(e decide.GraphEdge) GraphEdge {
			return GraphEdge{From: e.From, To: e.To, Answer: GraphBranch(e.Answer), Label: e.Label}
		}),
	}
	if t.Judge.Name != "" {
		view.Judge = &GraphPin{Name: t.Judge.Name, Version: t.Judge.Version}
	}
	if r := t.Recorded; r != nil {
		view.Recorded = &GraphRecordedRoute{CaseID: r.CaseID, To: r.To, Nodes: r.Nodes, Edges: mapped(r.Edges, func(h decide.GraphHop) GraphRecordedHop {
			return GraphRecordedHop{From: h.From, To: h.To, Answer: GraphBranch(h.Answer)}
		})}
	}
	return view
}

func FromGraphReplay(v decide.Replay) GraphReplay {
	return GraphReplay{
		Graph: v.Graph, Revision: v.Revision, Sampled: v.Sampled, Skipped: v.Skipped,
		Closed: v.Closed, Review: v.Review, Isolate: v.Isolate, Freeze: new(v.Freeze), Kill: v.Kill, Unavailable: v.Unavailable,
	}
}

func FromGraphCompare(v decide.CompareResult) GraphCompareResult {
	return GraphCompareResult{
		Sampled:      v.Sampled,
		Left:         FromGraphReplay(v.Left),
		Right:        FromGraphReplay(v.Right),
		ChangedCount: v.ChangedCount,
		Diffs: mapped(v.Diffs, func(d decide.CompareDiff) GraphCompareDiff {
			return GraphCompareDiff{
				EntryID:          d.EntryID,
				At:               d.At,
				Binary:           d.Binary,
				LeftOutcome:      d.LeftOutcome,
				RightOutcome:     d.RightOutcome,
				LeftProbability:  d.LeftProbability,
				RightProbability: d.RightProbability,
			}
		}),
	}
}

func FromGraphSource(v decide.GraphSource) GraphSource {
	return GraphSource{
		Name:     v.Name,
		Revision: v.Revision,
		About:    v.About,
		Yaml:     v.YAML,
		Topology: fromTopology(v.Topology),
	}
}

func FromGraphValidation(v decide.GraphValidation) GraphValidation {
	probs := v.Problems
	if probs == nil {
		probs = []string{}
	}
	return GraphValidation{
		Valid:    v.Valid,
		Name:     v.Name,
		Revision: v.Revision,
		Problems: probs,
		Topology: fromTopology(v.Topology),
	}
}

func FromGraphSave(v decide.SaveGraphResult) GraphSaveResult {
	return GraphSaveResult{
		Name:     v.Name,
		Revision: v.Revision,
		Yaml:     v.YAML,
		Topology: fromTopology(v.Topology),
	}
}
