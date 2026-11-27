package assist_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestAlertHelpExplainsBackgroundDeliveryWithEvidence(t *testing.T) {
	model := &reader{claims: []casework.Claim{{Text: "Review delivery and open the evidence.", Refs: []int{1}}}}
	service := assist.New(porttest.NewStore(), model, time.Now)
	result, err := service.Ask(t.Context(), assist.Request{Section: "alerts", Question: "How can I follow up on a notification?"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Sources) == 0 || !strings.Contains(model.brief.Document, "webhook") || !strings.Contains(model.brief.Document, "ledger") {
		t.Fatal("missing local guidance on delivery and evidence")
	}
}

func TestAlertHelpReportsDeliveryFromTheVisibleHistory(t *testing.T) {
	model := &reader{claims: []casework.Claim{{Text: "Some deliveries need attention.", Refs: []int{1}}}}
	service := assist.NewLive(porttest.NewStore(), model, time.Now, assist.Runtime{
		Alerts: func(context.Context) (alerts.Overview, error) {
			var page alerts.Overview
			page.Settings.Enabled = true
			page.Alerts = []alert.Record{{State: alert.Delivered, Deliveries: []alert.Receipt{
				{Channel: alert.Webhook, State: alert.Delivered}, {Channel: alert.Email, State: "uncertain"},
			}}, {State: alert.Failed}, {State: alert.Failed}, {State: alert.Pending}}
			return page, nil
		},
	})
	_, err := service.Ask(t.Context(), assist.Request{Section: "alerts", Question: "Did my notifications arrive?"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"enabled", "1 delivered", "2 failed", "1 pending", "0 with delivery disabled", "1 uncertain"} {
		if !strings.Contains(model.brief.Document, want) {
			t.Fatalf("missing %q in assistant delivery facts", want)
		}
	}
}

func TestSelectedAlertKeepsEvidenceAndDestinationLocal(t *testing.T) {
	id := strings.Repeat("f", 64)
	model := &reader{claims: []casework.Claim{{Text: "Review the correlated events.", Refs: []int{1, 2}}}}
	service := assist.NewLive(porttest.NewStore(), model, time.Now, assist.Runtime{
		Alerts: func(context.Context) (alerts.Overview, error) {
			var page alerts.Overview
			page.Settings.DestinationHost = "private.example"
			page.Alerts = []alert.Record{{
				ID: id, Kind: ledger.SignalTemporaryTCP, State: alert.Delivered, Attempts: 2,
				EvidenceIDs: []ledger.EntryID{"private-exec", "private-connect"},
			}}
			return page, nil
		},
	})
	q := assist.Request{Section: "alerts", AlertID: id, Question: "Did private-exec and private-connect for " + id + " reach private.example?"}
	_, err := service.Ask(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	wire := model.brief.Document + model.question
	for _, want := range []string{"TCP", "2 local ledger entries", "delivered after 2", "the selected alert"} {
		if !strings.Contains(wire, want) {
			t.Fatalf("selected evidence omitted %q", want)
		}
	}
	if strings.Contains(wire, "private") || strings.Contains(wire, id) {
		t.Fatal("selected alert disclosed local identifiers")
	}
	q.AlertID = strings.Repeat("a", 64)
	if _, err := service.Ask(t.Context(), q); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("stale selection: %v", err)
	}
	q.Section = "events"
	if _, err := service.Ask(t.Context(), q); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("cross-section selection: %v", err)
	}
}

func TestAlertHelpKeepsAnOlderEmailMessageIDLocal(t *testing.T) {
	model := &reader{claims: []casework.Claim{{Text: "Check the relay log.", Refs: []int{1}}}}
	service := assist.NewLive(porttest.NewStore(), model, time.Now, assist.Runtime{
		Alerts: func(context.Context) (alerts.Overview, error) {
			return alerts.Overview{
				Settings:          alerts.Settings{DestinationHost: "localhost"},
				HasUncertainEmail: true,
				Alerts:            []alert.Record{{ID: strings.Repeat("b", 64), State: alert.Delivered}},
			}, nil
		},
	})
	old := alert.Notification{ID: strings.Repeat("a", 64)}
	foreign := "<" + strings.Repeat("c", 64) + "@relay.example>"
	question := "Compare " + old.EmailMessageID() + " with " + foreign + "."
	_, err := service.Ask(t.Context(), assist.Request{Section: "alerts", Question: question})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(model.brief.Document+model.question, old.ID) || !strings.Contains(model.question, foreign) {
		t.Fatal("the model request must screen the local receipt and preserve the other relay's reference")
	}
}

func TestAlertHelpSeparatesEmailTelegramAndWebhookReceipts(t *testing.T) {
	id := strings.Repeat("e", 64)
	model := &reader{claims: []casework.Claim{{Text: "Review the delivery.", Refs: []int{1}}}}
	s := assist.NewLive(porttest.NewStore(), model, time.Now, assist.Runtime{Alerts: func(context.Context) (alerts.Overview, error) {
		return alerts.Overview{Channels: []alerts.ChannelSettings{
			{Channel: alert.Webhook}, {Channel: alert.Email, Enabled: true, DestinationHost: "private-relay.example"}, {Channel: alert.Telegram, Enabled: true, DestinationHost: "api.telegram.org"},
		}, Alerts: []alert.Record{{ID: id, Kind: ledger.SignalTemporaryExec, State: alert.Disabled, Deliveries: []alert.Receipt{
			{Channel: alert.Webhook, State: alert.Disabled}, {Channel: alert.Email, State: alert.Delivered, Attempts: 2}, {Channel: alert.Telegram, State: alert.Pending, Attempts: 1},
		}}}}, nil
	}})
	for _, selected := range []string{"", id} {
		_, err := s.Ask(t.Context(), assist.Request{Section: "alerts", AlertID: selected, Question: "What happened at private-relay.example and api.telegram.org?"})
		if err != nil {
			t.Fatal(err)
		}
		doc := model.brief.Document
		if strings.Contains(doc+model.question, "private-relay") || strings.Contains(doc+model.question, "api.telegram.org") {
			t.Fatal("receiver host entered provider request")
		}
		wants := []string{"Email delivery is enabled", "1 delivered", "Telegram delivery is enabled", "1 pending"}
		if selected != "" {
			wants = []string{"Webhook shows disabled", "Email shows delivered after 2", "Telegram shows pending after 1"}
		}
		for _, want := range wants {
			if !strings.Contains(doc, want) {
				t.Fatalf("missing delivery fact %q", want)
			}
		}
	}
}
