package healths

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// versionWait bounds the one read of the agent's version per connection.
const versionWait = 2 * time.Second

// Reading is one reading of the top bar: the words and their tone.
type Reading struct {
	Text, Tone string
}

// Instruments are the top bar's readings; a nil one has no source and the
// console says "not available". The host is the newest entry's, which the
// console reads itself.
type Instruments struct {
	Tetragon  *Reading
	Lost      *Reading
	Enforcing *string
	Budget    *string
	Waiting   *int
}

// Clause is Health's clause of the overview's sentence.
type Clause = words.Sentence

// Status answers the top bar. It never fails: what cannot be read is
// absent, and the failure is logged.
func (s *Service) Status(ctx context.Context) Instruments {
	conn := s.agents.State()
	in := Instruments{Tetragon: tetragonReading(conn.State, s.version(ctx, conn))}
	if from, once := s.observe(conn); once {
		_, all, err := s.losses(ctx, from)
		if err != nil {
			s.log.Warn("health: could not read the losses", "err", err)
		} else {
			in.Lost = lostReading(conn.State, once, all.lost)
		}
	}
	if s.o.Enforcing != nil {
		if e, ok := s.o.Enforcing(ctx); ok {
			in.Enforcing = &e
		}
	}
	if s.o.Desk != nil {
		if budget, waiting, ok := s.o.Desk(ctx); ok {
			in.Budget, in.Waiting = &budget, &waiting
		}
	}
	return in
}

// Overview answers Health's clause of the overview: empty without an
// agent, or before the first connection.
func (s *Service) Overview(ctx context.Context) Clause {
	conn := s.agents.State()
	from, once := s.observe(conn)
	if !once || conn.State == health.ConnNone || conn.State == health.ConnReplay {
		return Clause{}
	}
	_, all, err := s.losses(ctx, from)
	if err != nil {
		s.log.Warn("health: could not read the losses", "err", err)
		return Clause{}
	}
	return overviewClause(conn.State, all.lost)
}

// version is the agent's version while connected, read once per
// connection; "" when it cannot be read.
func (s *Service) version(ctx context.Context, conn health.Connection) string {
	if conn.State != health.ConnConnected {
		return ""
	}
	a, err := s.agents.Agent()
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, versionWait)
	defer cancel()
	info, err := s.agentInfo(ctx, conn, a)
	if err != nil {
		s.log.Debug("health: could not read the agent's version", "err", err)
		return ""
	}
	return info.Version
}
