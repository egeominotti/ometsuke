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

// Keep receiver hostnames, local evidence identifiers and observation details out of
// provider requests. The browser can open the original evidence on the host.
func (s *Service) alertFacts(ctx context.Context, q *Request) ([]fact, error) {
	page, err := s.runtime.Alerts(ctx)
	if err != nil {
		return nil, err
	}
	aliases := []questionAlias{{page.Settings.DestinationHost, "the configured receiver"}}
	enabled := map[alert.Channel]bool{alert.Webhook: page.Settings.Enabled}
	for _, cfg := range page.Channels {
		aliases = append(aliases, questionAlias{cfg.DestinationHost, "the configured receiver"})
		enabled[cfg.Channel] = cfg.Enabled
	}
	for _, row := range page.Alerts {
		aliases = append(aliases, questionAlias{row.ID, "a local alert"})
		for _, id := range row.EvidenceIDs {
			aliases = append(aliases, questionAlias{string(id), "a local ledger entry"})
		}
	}
	q.aliasValues(aliases)
	counts := make(map[alert.Channel]map[alert.State]int)
	for _, channel := range alert.Channels() {
		counts[channel] = make(map[alert.State]int)
	}
	for _, row := range page.Alerts {
		if len(row.Deliveries) == 0 {
			row.CompleteReceipts()
		}
		if q.AlertID != "" && row.ID == q.AlertID {
			evidence := signalView(ledger.ThreatSignal{Kind: row.Kind})
			facts := []fact{
				reading("Alert classification: %s. %s", evidence.Title, evidence.Detail),
				reading("The selected alert links to %d local ledger entries.", len(row.EvidenceIDs)),
			}
			for _, receipt := range row.Deliveries {
				facts = append(facts, reading("%s shows %s after %d recorded attempts.", receipt.Channel.Label(), receipt.State, receipt.Attempts))
			}
			return facts, nil
		}
		for _, receipt := range row.Deliveries {
			counts[receipt.Channel][receipt.State]++
		}
	}
	if q.AlertID != "" {
		return nil, errs.Conflict("The selected alert is no longer in the recent list", "Refresh Alert to select a current record.")
	}
	var facts []fact
	for _, channel := range alert.Channels() {
		state := "disabled"
		if enabled[channel] {
			state = "enabled"
		}
		count := counts[channel]
		facts = append(facts, reading("%s delivery is %s. The newest local alert records include %d delivered, %d failed, %d pending and %d with delivery disabled on this channel.", channel.Label(), state, count[alert.Delivered], count[alert.Failed], count[alert.Pending], count[alert.Disabled]))
		if n := count[alert.Uncertain]; n > 0 {
			facts = append(facts, reading("The newest %s receipts include %d uncertain. The operator can check the relay log before resolving each receipt.", channel.Label(), n))
		}
	}
	return facts, nil
}
