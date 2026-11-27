// Package audits reads the audit log: the rows of the Audit log screen, in
// the server's words, and the export of every record as JSON lines. It
// writes nothing: records are appended by the use case whose change they
// record, in the same unit of work.
package audits

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// MaxRows is the most rows Rows returns; listAudit asks for this many.
const MaxRows = 500

// Row is one entry of the Audit log screen.
type Row struct {
	ID      int64
	At      time.Time
	Verdict string // approved, rejected, machine
	What    string // what changed
	Target  string // what it changed
	Reason  string // the reason given with the seal, or why Ometsuke did it
	By      string // who sealed it, or Ometsuke
	Source  string // where the reason came from: written, draft-accepted, draft-edited, machine
}

// Service reads the audit log. It is safe for concurrent use.
type Service struct{ uow port.UnitOfWork }

// New returns a Service over uow's audit log.
func New(uow port.UnitOfWork) *Service { return &Service{uow: uow} }

// Rows returns the newest limit rows, newest first; a limit outside 1 to
// MaxRows is errs.ErrInvalid.
func (s *Service) Rows(ctx context.Context, limit int) ([]Row, error) {
	if limit < 1 || limit > MaxRows {
		return nil, errs.Invalid("The limit is out of range", fmt.Sprintf("Ask for 1 to %d rows.", MaxRows))
	}
	var records []audit.Record
	if err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		records, err = r.Audit().Newest(ctx, limit)
		return err
	}); err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	for _, r := range records {
		rows = append(rows, rowOf(r))
	}
	return rows, nil
}

// line is one record of the export, with the names of the audit table.
type line struct {
	ID           int64     `json:"id"`
	At           time.Time `json:"at"`
	ActorKind    string    `json:"actor_kind"`
	ActorName    string    `json:"actor_name"`
	Verdict      string    `json:"verdict"`
	Action       string    `json:"action"`
	Subject      string    `json:"subject"`
	Detail       string    `json:"detail"`
	Reason       string    `json:"reason"`
	ReasonSource string    `json:"reason_source"`
}

// Export writes every record to w, oldest first, as one JSON object per
// line. The first read captures the highest ID. Later reads page through
// these immutable records, releasing the reader before writing to w.
func (s *Service) Export(ctx context.Context, w io.Writer) error {
	const pageSize = 128
	b := bufio.NewWriter(w)
	enc := json.NewEncoder(b)
	var through int64
	var after *audit.Record
	for {
		var page []audit.Record
		err := s.uow.Read(ctx, func(r port.Repos) (err error) {
			log := r.Audit()
			if after == nil {
				through, err = log.LastID(ctx)
				if err != nil || through == 0 {
					return err
				}
			}
			page, err = log.ExportPage(ctx, through, after, pageSize)
			return err
		})
		if err != nil {
			return err
		}
		for _, rec := range page {
			if err := enc.Encode(line{
				ID: rec.ID, At: rec.At.UTC(), ActorKind: string(rec.Actor.Kind), ActorName: rec.Actor.Name,
				Verdict: string(rec.Verdict), Action: string(rec.Action), Subject: rec.Subject,
				Detail: rec.Detail, Reason: rec.Reason, ReasonSource: string(rec.Source),
			}); err != nil {
				return fmt.Errorf("write the export: %w", err)
			}
		}
		if len(page) < pageSize {
			break
		}
		after = &page[len(page)-1]
	}
	if err := b.Flush(); err != nil {
		return fmt.Errorf("write the export: %w", err)
	}
	return nil
}
