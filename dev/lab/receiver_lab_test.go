package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/alertdelivery"
	"github.com/egeominotti/ometsuke/internal/adapter/judge/jev"
	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/adapter/webhook"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func localReceivers(t *testing.T) (*httptest.Server, int, *devInbox) {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	mux := http.NewServeMux()
	inbox := new(devInbox)
	serveReceivers(ctx, mux, inbox, ln)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	_, raw, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(raw)
	return srv, port, inbox
}

func TestReceiversRecordMatchingAlertOnAllChannels(t *testing.T) {
	srv, port, inbox := localReceivers(t)
	sink, err := alertdelivery.NewWithTelegramLoopback(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	n := alert.Notification{ID: "matching-alert", Kind: ledger.SignalTemporaryTCP, ObservedAt: time.Unix(1, 0).UTC()}
	if err := webhook.New().Send(t.Context(), srv.URL+"/webhook", n); err != nil {
		t.Fatal(err)
	}
	destinations := []alert.Destination{
		{Channel: alert.Email, SMTPHost: "127.0.0.1", SMTPMode: "loopback", SMTPPort: port, From: "sender@example.test", To: "recipient@example.test"},
		{Channel: alert.Telegram, BotToken: demoBotToken, ChatID: "-1234"},
	}
	for _, d := range destinations {
		marked := false
		if err := sink.Send(t.Context(), d, n, func(context.Context) error {
			marked = true
			return nil
		}); err != nil {
			t.Fatalf("send %s: %v", d.Channel, err)
		}
		if marked != (d.Channel == alert.Email) {
			t.Fatalf("unexpected email handoff for %s: %v", d.Channel, marked)
		}
	}
	rows := inbox.snapshot()
	if len(rows) != 3 {
		t.Fatalf("captured %d messages", len(rows))
	}
	for i, c := range []string{"webhook", "email", "telegram"} {
		if rows[i].Channel != c || !strings.Contains(rows[i].Text, n.ID) || rows[i].ReceivedAt.IsZero() {
			t.Fatalf("missing %s receipt", c)
		}
	}
}

func TestLabProvidersSpeakJudgeAndExplainerProtocols(t *testing.T) {
	srv, _, inbox := localReceivers(t)
	j, err := jev.New(srv.URL, "TYPESAFE_API_KEY", func() string { return "synthetic" })
	if err != nil {
		t.Fatal(err)
	}
	result, _, err := j.Judge(t.Context(), "jev-1.14.0", "Is the synthetic activity suspicious?", "Numbered synthetic event.")
	if err != nil || !result.Judged || result.Probability != 0.94 {
		t.Fatalf("judge: %+v, %v", result, err)
	}
	model := llm.NewEndpoint("openai-chat", srv.URL+"/v1", "simulated-explainer", func() string { return "" }, "schema")
	b := port.Brief{Document: "[1] Synthetic event.", Evidence: 1}
	draft, _, err := model.Explain(t.Context(), b)
	if err != nil || len(draft.Claims) != 1 || len(draft.Claims[0].Refs) != 1 || draft.Claims[0].Refs[0] != 1 {
		t.Fatalf("draft: %+v, %v", draft, err)
	}
	claims, _, err := model.Answer(t.Context(), b, "What is this?")
	if err != nil || len(claims) != 1 {
		t.Fatalf("answer: %+v, %v", claims, err)
	}
	b.Operation = "autonomous_assessment"
	claims, _, err = model.Answer(t.Context(), b, "Classify.")
	if err != nil || len(claims) != 1 || claims[0].Text != "INSUFFICIENT" {
		t.Fatalf("assessment: %+v, %v", claims, err)
	}
	if len(inbox.snapshot()) != 0 {
		t.Error("provider document entered notification inbox")
	}
}

func TestReceiversRejectInvalidMessages(t *testing.T) {
	srv, _, inbox := localReceivers(t)
	for _, tc := range []struct{ path, body string }{
		{"/webhook", "{}"},
		{"/webhook", strings.Repeat("x", 100000)},
		{"/bot123:wrong/sendMessage", `{"chat_id":123,"text":"test"}`},
		{"/bot" + demoBotToken + "/sendMessage", `{"chat_id":123,"text":""}`},
	} {
		resp, err := http.Post(srv.URL+tc.path, "application/json", strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode < 400 {
			t.Errorf("accepted bad %s request", tc.path)
		}
	}
	if len(inbox.snapshot()) != 0 {
		t.Error("invalid notification entered inbox")
	}
	data, err := json.Marshal(inbox.snapshot())
	if err != nil || string(data) != "[]" {
		t.Errorf("empty inbox: %s, %v", data, err)
	}
}
