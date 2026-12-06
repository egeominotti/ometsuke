package healths

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/agent"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// densityWindow is the span of the ledger stage's load.
const densityWindow = 15 * time.Minute

// Report is the Health screen (contract section 5, "Health").
type Report struct {
	Summary    words.Sentence
	Stages     []StageRow // in the order events pass them
	KernelLine string
	Probes     []ProbeRow
	Agent      AgentRows
}

// StageRow is one stage an event passes: what it lost since Ometsuke
// connected, and when it last lost any (zero when it lost none).
type StageRow struct {
	Stage, What, Load string
	Lost              uint64
	LostAt            time.Time
	Tone              string
}

// ProbeRow is one thing the kernel can or cannot do for a policy.
type ProbeRow struct {
	Name, Note, State, Tone string
}

// AgentRows is what is known of the agent; ConnectedSince is zero before
// the first connection.
type AgentRows struct {
	Version, Socket         string
	ConnectedSince          time.Time
	Rows                    []AgentRow
	NoticeTitle, NoticeText string
}

// AgentRow is one more row of the agent; Mono for a value the agent or the
// operator wrote.
type AgentRow struct {
	Label, Value string
	Mono         bool
}

// Report answers the Health screen. Without an agent, or while replaying,
// it is the errs.NotConfigured of contract section 2. While connecting or
// reconnecting it is a report of what was seen, with the ledger stage only
// and what the agent last said of itself.
func (s *Service) Report(ctx context.Context) (Report, error) {
	conn := s.agents.State()
	switch conn.State {
	case health.ConnNone:
		return Report{}, errs.NotConfigured(agent.NotConnectedTitle, agent.NotConnectedDetail)
	case health.ConnReplay:
		return Report{}, errs.NotConfigured(agent.ReplayingTitle, agent.ReplayingDetail)
	}
	since, once := s.observe(conn)
	from := since
	if !once {
		from = conn.Since // nothing was lost since a connection that never opened
	}
	by, all, err := s.losses(ctx, from)
	if err != nil {
		return Report{}, err
	}
	in := summaryInput{state: conn.State, socket: conn.Socket, lost: all.lost, lastLost: all.at, metricsURL: s.o.MetricsURL}
	var (
		stages []StageRow
		info   health.AgentInfo
		cache  *health.Cache
	)
	if conn.State == health.ConnConnected {
		a, err := s.agents.Agent()
		if err != nil {
			if errors.Is(err, errs.ErrUnavailable) {
				conn = s.agents.State()
				in.state = conn.State
				info = s.knownInfo(conn.Socket)
				if in.lastEntry, err = s.newestEntry(ctx); err != nil {
					return Report{}, err
				}
			} else {
				return Report{}, err
			}
		} else {
			if info, err = s.agentInfo(ctx, conn, a); err != nil {
				return Report{}, err
			}
			var loss health.Loss
			loss, in.metrics = s.readMeter(ctx)
			if in.metrics == metricsRead {
				stages = meteredRows(loss, a.Stream(), by)
				cache = &loss.Cache
			}
		}
	} else {
		info = s.knownInfo(conn.Socket)
		if in.lastEntry, err = s.newestEntry(ctx); err != nil {
			return Report{}, err
		}
	}
	density, err := s.ledger.Density(ctx, densityWindow, 0)
	if err != nil {
		return Report{}, err
	}
	stages = append(stages, stageRow(health.StageLedger, uint64(max(density.Total, 0)), by[health.StageLedger]))
	return Report{
		Summary:    summary(in),
		Stages:     stages,
		KernelLine: kernelLine(s.host(ctx)),
		Probes:     probeRows(info.Probes),
		Agent:      agentRows(conn, since, info, cache),
	}, nil
}

// meteredRows are the rows of the stages Tetragon's metrics measure.
func meteredRows(loss health.Loss, stream health.Stream, by map[health.Stage]lossOf) []StageRow {
	rows := make([]StageRow, 0, len(health.MeteredStages()))
	for _, st := range health.MeteredStages() {
		r, _ := loss.Reading(st)
		n := r.Passed
		if st == health.StageStream {
			n = stream.Received
		}
		l := by[st]
		if st == health.StageProcessData {
			l = lossOf{} // an incomplete event goes out all the same
		}
		rows = append(rows, stageRow(st, n, l))
	}
	return rows
}

// agentRows is what is known of the agent; cache is nil without metrics.
func agentRows(conn health.Connection, since time.Time, info health.AgentInfo, cache *health.Cache) AgentRows {
	var rows []AgentRow
	if cache != nil {
		rows = append(rows, AgentRow{Label: "Process cache", Value: cacheValue(*cache), Mono: true})
	}
	rows = append(rows,
		AgentRow{Label: "Event filter", Value: filterValue(conn.Filter), Mono: true},
		AgentRow{Label: "Policies kept by", Value: keptBy},
	)
	return AgentRows{
		Version: versionText(info.Version), Socket: conn.Socket, ConnectedSince: since,
		Rows: rows, NoticeTitle: noticeTitle, NoticeText: noticeText,
	}
}

// readMeter scrapes the metrics, if an address was given.
func (s *Service) readMeter(ctx context.Context) (health.Loss, metricsState) {
	if s.o.Meter == nil {
		return health.Loss{}, metricsOff
	}
	loss, err := s.o.Meter.Loss(ctx)
	if err != nil {
		return health.Loss{}, metricsDown
	}
	return loss, metricsRead
}

// newestEntry is the time of the newest entry; zero for an empty ledger.
func (s *Service) newestEntry(ctx context.Context) (time.Time, error) {
	page, err := s.ledger.Entries(ctx, ledger.Query{Limit: 1})
	if err != nil || len(page.Entries) == 0 {
		return time.Time{}, err
	}
	return page.Entries[0].At, nil
}

// host reads the kernel, if a probe was given.
func (s *Service) host(ctx context.Context) health.Host {
	if s.o.Host == nil {
		return health.Host{}
	}
	return s.o.Host.Host(ctx)
}
