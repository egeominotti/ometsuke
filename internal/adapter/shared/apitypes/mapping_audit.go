package apitypes

import "github.com/egeominotti/ometsuke/internal/app/audits"

// FromAuditRows maps the Audit log screen's rows, in their order; the list
// is present, [] when empty.
func FromAuditRows(rows []audits.Row) Audit {
	out := make([]AuditRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, AuditRow{
			ID: r.ID, At: r.At.UTC(), Verdict: AuditVerdict(r.Verdict), What: r.What, Target: r.Target,
			Reason: r.Reason, By: r.By, ReasonSource: ReasonSource(r.Source),
		})
	}
	return Audit{Rows: out}
}
