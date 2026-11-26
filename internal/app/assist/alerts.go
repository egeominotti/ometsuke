package assist

import (
	"context"
	"encoding/hex"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func validAlertID(id string) bool {
	if len(id) != 64 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

// Keep the webhook, local evidence identifiers and observation details out of
// provider requests. The browser can open the original evidence on the host.
func (s *Service) alertFacts(ctx context.Context, q *Request) ([]fact, error) {
	page, err := s.runtime.Alerts(ctx)
	if err != nil {
		return nil, err
	}
	aliases := []questionAlias{{page.Settings.DestinationHost, "the configured receiver"}}
	for _, row := range page.Alerts {
		aliases = append(aliases, questionAlias{row.ID, "a local alert"})
		for _, id := range row.EvidenceIDs {
			aliases = append(aliases, questionAlias{string(id), "a local ledger entry"})
		}
	}
	q.aliasValues(aliases)
	count := map[alert.State]int{}
	for _, row := range page.Alerts {
		count[row.State]++
		if q.AlertID != "" && row.ID == q.AlertID {
			evidence := signalView(ledger.ThreatSignal{Kind: row.Kind})
			return []fact{
				reading("Alert classification: %s. %s", evidence.Title, evidence.Detail),
				reading("The selected alert links to %d local ledger entries. Its delivery state is %s after %d recorded attempts.", len(row.EvidenceIDs), row.State, row.Attempts),
			}, nil
		}
	}
	if q.AlertID != "" {
		return nil, errs.Conflict("The selected alert is no longer in the recent list", "Refresh Alert to select a current record.")
	}
	state := "disabled"
	if page.Settings.Enabled {
		state = "enabled"
	}
	return []fact{reading("Webhook delivery is %s. The newest local alert records include %d delivered, %d failed, %d pending and %d with delivery disabled.", state, count[alert.Delivered], count[alert.Failed], count[alert.Pending], count[alert.Disabled])}, nil
}
