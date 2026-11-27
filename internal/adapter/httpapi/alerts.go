package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) GetAlerts(ctx context.Context, _ apitypes.GetAlertsRequestObject) (apitypes.GetAlertsResponseObject, error) {
	if s.alerts == nil {
		return nil, notBuilt()
	}
	overview, err := s.alerts.Overview(ctx)
	if err != nil {
		return nil, err
	}
	out := apitypes.GetAlerts200JSONResponse{
		Settings: alertSettings(overview.Settings),
		Alerts:   make([]apitypes.AlertRecord, 0, len(overview.Alerts)),
	}
	for _, a := range overview.Alerts {
		evidence := make([]string, len(a.EvidenceIDs))
		for i, id := range a.EvidenceIDs {
			evidence[i] = string(id)
		}
		row := apitypes.AlertRecord{
			ID: a.ID, Kind: string(a.Kind), Title: ledger.SignalTitle(a.Kind),
			Severity: apitypes.Severity(ledger.SignalSeverity(a.Kind).String()), ObservedAt: a.ObservedAt,
			EvidenceIds: evidence, DeliveryState: apitypes.AlertRecordDeliveryState(a.State), Attempts: a.Attempts,
		}
		if e := a.Egress; e != nil {
			row.Egress = &apitypes.EgressAlert{Key: e.Key, Generation: e.Generation, Address: e.Address, Port: e.Port, Revision: e.Revision, Count: e.Count, Last: e.Last}
		}
		out.Alerts = append(out.Alerts, row)
	}
	return out, nil
}

func (s *server) UpdateAlertSettings(ctx context.Context, req apitypes.UpdateAlertSettingsRequestObject) (apitypes.UpdateAlertSettingsResponseObject, error) {
	if req.Body == nil {
		return nil, errs.Invalid(invalidTitle, "Provide the webhook settings.")
	}
	if s.alerts == nil {
		return nil, notBuilt()
	}
	saved, err := s.alerts.Configure(ctx, req.Body.Enabled, req.Body.WebhookURL, req.Body.ExpectedRevision)
	if err != nil {
		return nil, err
	}
	return apitypes.UpdateAlertSettings200JSONResponse(alertSettings(saved)), nil
}

func alertSettings(s alerts.Settings) apitypes.AlertSettings {
	return apitypes.AlertSettings{Enabled: s.Enabled, DestinationHost: s.DestinationHost, Revision: s.Revision}
}
