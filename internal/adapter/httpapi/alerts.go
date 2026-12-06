package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) GetAlerts(ctx context.Context, _ apitypes.GetAlertsRequestObject) (apitypes.GetAlertsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global alert channels"); err != nil {
		return nil, err
	}
	if s.alerts == nil {
		return nil, notBuilt()
	}
	overview, err := s.alerts.Overview(ctx)
	if err != nil {
		return nil, err
	}
	channels := make([]apitypes.AlertChannelSettings, 0, len(overview.Channels))
	for _, channel := range overview.Channels {
		channels = append(channels, alertChannelSettings(channel))
	}
	out := apitypes.GetAlerts200JSONResponse{
		Channels: &channels,
		Settings: alertSettings(overview.Settings),
		Alerts:   make([]apitypes.AlertRecord, 0, len(overview.Alerts)),
	}
	if overview.HasUncertainEmail {
		out.HasUncertainEmail = new(true)
	}
	for _, a := range overview.Alerts {
		evidence := make([]string, len(a.EvidenceIDs))
		for i, id := range a.EvidenceIDs {
			evidence[i] = string(id)
		}
		receipts := make([]apitypes.AlertChannelReceipt, 0, len(a.Deliveries))
		for _, r := range a.Deliveries {
			receipts = append(receipts, alertReceipt(a.Notification, r))
		}
		row := apitypes.AlertRecord{
			Deliveries: &receipts,
			ID:         a.ID, Kind: string(a.Kind), Title: ledger.SignalTitle(a.Kind),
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

func alertReceipt(n alert.Notification, r alert.Receipt) apitypes.AlertChannelReceipt {
	out := apitypes.AlertChannelReceipt{Channel: apitypes.AlertChannel(r.Channel), State: apitypes.AlertChannelReceiptState(r.State), Attempts: r.Attempts}
	if r.Channel == alert.Email && r.State == alert.Uncertain {
		out.AttemptRevision = new(r.AttemptRevision)
		out.MessageID = new(n.EmailMessageID())
	}
	return out
}

func (s *server) ListUncertainEmails(ctx context.Context, req apitypes.ListUncertainEmailsRequestObject) (apitypes.ListUncertainEmailsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global alert email queues"); err != nil {
		return nil, err
	}
	if s.alerts == nil {
		return nil, notBuilt()
	}
	after := ""
	if req.Params.After != nil {
		after = *req.Params.After
		if after == "" {
			return nil, errs.Invalid(invalidTitle, "Provide a cursor from the preceding page or omit it.")
		}
	}
	records, next, err := s.alerts.UncertainEmails(ctx, after)
	if err != nil {
		return nil, err
	}
	out := apitypes.ListUncertainEmails200JSONResponse{Emails: make([]apitypes.UncertainEmail, 0, len(records))}
	for _, record := range records {
		for _, r := range record.Deliveries {
			out.Emails = append(out.Emails, apitypes.UncertainEmail{ID: record.ID, ObservedAt: record.ObservedAt, Receipt: alertReceipt(record.Notification, r)})
		}
	}
	if next != "" {
		out.Next = new(next)
	}
	return out, nil
}

func (s *server) UpdateAlertSettings(ctx context.Context, req apitypes.UpdateAlertSettingsRequestObject) (apitypes.UpdateAlertSettingsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids changing global alert settings"); err != nil {
		return nil, err
	}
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

func (s *server) UpdateAlertChannel(ctx context.Context, req apitypes.UpdateAlertChannelRequestObject) (apitypes.UpdateAlertChannelResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids changing global alert channels"); err != nil {
		return nil, err
	}
	if s.alerts == nil {
		return nil, notBuilt()
	}
	b := req.Body
	if b == nil {
		return nil, errs.Invalid(invalidTitle, "Provide the delivery settings for this channel.")
	}
	saved, err := s.alerts.ConfigureChannel(ctx, alert.Channel(req.Channel), alerts.ChannelUpdate{
		Enabled: b.Enabled, Remove: b.Remove != nil && *b.Remove, ExpectedRevision: b.ExpectedRevision,
		WebhookURL: b.WebhookURL, SMTPHost: b.SMTPHost, SMTPPort: b.SMTPPort, SMTPMode: (*string)(b.SMTPMode),
		SMTPUser: b.SMTPUser, SMTPPassword: b.SMTPPassword, From: b.From, To: b.To, BotToken: b.BotToken, ChatID: b.ChatID,
		SlackWebhookURL: b.SlackWebhookURL, PagerDutyRoutingKey: b.PagerdutyRoutingKey, PagerDutyEndpoint: b.PagerdutyEndpoint,
		SyslogHost: b.SyslogHost, SyslogPort: b.SyslogPort, SyslogTLS: b.SyslogTLS,
		OTLPEndpoint: b.OtlpEndpoint, OTLPBearerToken: b.OtlpBearerToken,
	})
	if err != nil {
		return nil, err
	}
	return apitypes.UpdateAlertChannel200JSONResponse(alertChannelSettings(saved)), nil
}

func alertChannelSettings(s alerts.ChannelSettings) apitypes.AlertChannelSettings {
	return apitypes.AlertChannelSettings{Channel: apitypes.AlertChannel(s.Channel), Enabled: s.Enabled, Configured: s.Configured, DestinationHost: s.DestinationHost, Revision: s.Revision}
}

func (s *server) ResolveAlertEmail(ctx context.Context, req apitypes.ResolveAlertEmailRequestObject) (apitypes.ResolveAlertEmailResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids resolving global alert emails"); err != nil {
		return nil, err
	}
	b := req.Body
	if b == nil {
		return nil, errs.Invalid(invalidTitle, "Provide the verified email delivery outcome.")
	}
	if s.alerts == nil {
		return nil, notBuilt()
	}
	if err := s.alerts.ResolveEmail(ctx, req.ID, b.ExpectedAttempts, b.ExpectedRevision, string(b.Resolution)); err != nil {
		return nil, err
	}
	return apitypes.ResolveAlertEmail204Response{}, nil
}
