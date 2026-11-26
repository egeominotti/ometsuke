package sqlite

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"time"
)

type evaluationRepo repos

func (r evaluationRepo) Exists(ctx context.Context, e ledger.EntryID, g string) (bool, error) {
	var ok bool
	err := r.tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM evaluations WHERE entry=? AND graph=?)", e, g).Scan(&ok)
	return ok, err
}
func (r evaluationRepo) Record(ctx context.Context, e port.Evaluation, js []port.JudgmentRow) error {
	res, err := r.tx.ExecContext(ctx, `INSERT INTO evaluations(entry,graph,revision,at,outcome,case_id,error) VALUES(?,?,?,?,?,NULLIF(?,0),?) ON CONFLICT(entry,graph) DO NOTHING`, e.Entry, e.Graph, e.Revision, nanos(e.At), e.Outcome, e.Case, e.Error)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errs.ErrConflict
	}
	for _, j := range js {
		_, err = r.tx.ExecContext(ctx, `INSERT INTO judgments(entry,graph,step,revision,judge,version,judged,probability,answer,at) VALUES(?,?,?,?,?,?,?,?,?,?)`, j.Entry, j.Graph, j.Step, j.Revision, j.Pin.Name, j.Pin.Version, j.Judged, j.Probability, j.Answer, nanos(j.At))
		if err != nil {
			return err
		}
	}
	return nil
}
func (r evaluationRepo) Dropped(ctx context.Context, date string, n int) error {
	if n < 0 {
		return errs.ErrInvalid
	}
	if err := budget.CheckDate(date); err != nil {
		return err
	}
	_, err := r.tx.ExecContext(ctx, `INSERT INTO evaluation_drops(date,n) VALUES(?,?) ON CONFLICT(date) DO UPDATE SET n=n+excluded.n`, date, n)
	return err
}
func (r evaluationRepo) Counts(ctx context.Context, since time.Time) (reached, closed, person, dropped int, err error) {
	err = r.tx.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(*) FILTER (WHERE outcome='closed'),COUNT(*) FILTER (WHERE outcome='case'),
 (SELECT COALESCE(SUM(n),0) FROM evaluation_drops WHERE date>=?) FROM evaluations WHERE at>=?`, budget.DateOf(since), nanos(since)).Scan(&reached, &closed, &person, &dropped)
	return
}
func (r evaluationRepo) Answers(ctx context.Context, g, step string, since time.Time) (no, uncertain, yes int, err error) {
	err = r.tx.QueryRowContext(ctx, `SELECT COUNT(*) FILTER (WHERE answer='no'),COUNT(*) FILTER (WHERE answer='uncertain'),COUNT(*) FILTER (WHERE answer='yes') FROM judgments WHERE graph=? AND step=? AND at>=?`, g, step, nanos(since)).Scan(&no, &uncertain, &yes)
	return
}
