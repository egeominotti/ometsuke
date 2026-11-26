package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"time"
)

func (r evaluationRepo) GraphReadings(ctx context.Context, graph string, revision int, step string, since time.Time) (port.GraphReadings, error) {
	var v port.GraphReadings
	err := r.tx.QueryRowContext(ctx, `SELECT
 (SELECT COUNT(*) FROM evaluations WHERE graph=?1 AND revision=?2 AND at>=?4),
 COUNT(*) FILTER (WHERE j.answer='no'), COUNT(*) FILTER (WHERE j.answer='uncertain'),
 COUNT(*) FILTER (WHERE j.answer='yes'),
 COUNT(*) FILTER (WHERE j.answer='yes' AND c.state='sealed' AND json_extract(c.seal,'$.Verdict')='rejected')
 FROM judgments j JOIN evaluations e USING(entry, graph) LEFT JOIN cases c ON e.case_id=c.id
 WHERE j.graph=?1 AND j.revision=?2 AND j.step=?3 AND j.at>=?4`, graph, revision, step, nanos(since)).Scan(&v.Reached, &v.No, &v.Uncertain, &v.Yes, &v.Rejected)
	return v, err
}

func (r evaluationRepo) RecordedProbability(ctx context.Context, key port.JudgmentKey) (float64, bool, error) {
	var p float64
	err := r.tx.QueryRowContext(ctx, `SELECT j.probability FROM judgments j
 JOIN evaluations e USING(entry,graph,revision)
 WHERE j.entry=? AND j.graph=? AND j.revision=? AND j.step=?
 AND j.judge=? AND j.version=? AND j.judged=1`, key.Entry, key.Graph, key.Revision, key.Step, key.Pin.Name, key.Pin.Version).Scan(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return p, err == nil, err
}
