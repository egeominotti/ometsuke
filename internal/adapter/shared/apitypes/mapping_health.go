package apitypes

import (
	"math"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// FromReport maps the Health screen; every list is present, [] when empty.
func FromReport(r healths.Report) Health {
	stages := make([]HealthStage, 0, len(r.Stages))
	for _, s := range r.Stages {
		lost := StageLost{Count: count(s.Lost)}
		if !s.LostAt.IsZero() {
			at := s.LostAt.UTC()
			lost.At = &at
		}
		stages = append(stages, HealthStage{Stage: s.Stage, What: s.What, Load: s.Load, Lost: lost, Tone: Tone(s.Tone)})
	}
	probes := make([]KernelProbe, 0, len(r.Probes))
	for _, p := range r.Probes {
		probes = append(probes, KernelProbe{Name: p.Name, Note: p.Note, State: p.State, Tone: Tone(p.Tone)})
	}
	rows := make([]AgentRow, 0, len(r.Agent.Rows))
	for _, row := range r.Agent.Rows {
		rows = append(rows, AgentRow{Label: row.Label, Value: row.Value, Mono: row.Mono})
	}
	var since *time.Time
	if !r.Agent.ConnectedSince.IsZero() {
		t := r.Agent.ConnectedSince.UTC()
		since = &t
	}
	return Health{
		Summary: FromSentence(r.Summary),
		Stages:  stages,
		Kernel:  HealthKernel{Line: r.KernelLine, Probes: probes},
		Agent: HealthAgent{
			Version: r.Agent.Version, Socket: r.Agent.Socket, ConnectedSince: since,
			Rows: rows, Notice: HealthNotice{Title: r.Agent.NoticeTitle, Text: r.Agent.NoticeText},
		},
	}
}

// FromInstruments maps the top bar's readings; an absent one stays absent.
func FromInstruments(in healths.Instruments) Status {
	reading := func(r *healths.Reading) *Reading {
		if r == nil {
			return nil
		}
		return &Reading{Text: r.Text, Tone: Tone(r.Tone)}
	}
	return Status{Tetragon: reading(in.Tetragon), Lost: reading(in.Lost), Enforcing: in.Enforcing, Budget: in.Budget, Waiting: in.Waiting}
}

// FromClause maps Health's clause of the overview.
func FromClause(c healths.Clause) HealthOverview { return HealthOverview{Clause: FromSentence(c)} }

// count is n as a wire integer, kept at the bound past it.
func count(n uint64) int { return int(min(n, math.MaxInt, health.MaxLossCount)) }
