package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"time"
)

// The lab accepts one synthetic Bot API token. A real token has no matching route.
const demoBotToken = "123456:ometsuke_simulator"

type inboxEntry struct {
	Channel    string    `json:"channel"`
	Text       string    `json:"text"`
	ReceivedAt time.Time `json:"received_at"`
}

type devInbox struct {
	mu   sync.Mutex
	rows []inboxEntry
}

func (in *devInbox) add(channel, text string) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if len(in.rows) == 256 {
		in.rows = in.rows[:copy(in.rows, in.rows[1:])]
	}
	in.rows = append(in.rows, inboxEntry{channel, text, time.Now().UTC()})
}

func (in *devInbox) snapshot() []inboxEntry {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]inboxEntry{}, in.rows...)
}

func startReceivers(ctx context.Context, mux *http.ServeMux, inbox *devInbox) error {
	ln, err := net.Listen("tcp4", "127.0.0.1:2525")
	if err != nil {
		return err
	}
	serveReceivers(ctx, mux, inbox, ln)
	return nil
}

func serveReceivers(ctx context.Context, mux *http.ServeMux, inbox *devInbox, smtpListener net.Listener) {
	context.AfterFunc(ctx, func() { smtpListener.Close() })
	go serveLocalSMTP(ctx, smtpListener, inbox)
	mux.HandleFunc("POST /webhook", localReceiver(inbox.webhook))
	mux.HandleFunc("POST /bot"+demoBotToken+"/sendMessage", localReceiver(inbox.telegram))
	mux.HandleFunc("POST /v1/systemone", localReceiver(simulateJudge))
	mux.HandleFunc("POST /decisions/v1/systemone", localReceiver(simulateJudge))
	mux.HandleFunc("POST /v1/chat/completions", localReceiver(simulateChat))
}

func localReceiver(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		peer, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil || !peer.Addr().IsLoopback() {
			http.Error(w, "local simulation only", http.StatusForbidden)
			return
		}
		handler(w, r)
	}
}

func receiveJSON(w http.ResponseWriter, r *http.Request, dst any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	decoder := json.NewDecoder(r.Body)
	if decoder.Decode(dst) != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid simulation request", http.StatusBadRequest)
		return false
	}
	return true
}

func replyJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (in *devInbox) webhook(w http.ResponseWriter, r *http.Request) {
	var n struct {
		ID         string    `json:"id"`
		Kind       string    `json:"kind"`
		Severity   string    `json:"severity"`
		ObservedAt time.Time `json:"observed_at"`
	}
	if !receiveJSON(w, r, &n, 16384) {
		return
	}
	if n.ID == "" || n.Kind == "" || n.Severity == "" || n.ObservedAt.IsZero() {
		http.Error(w, "incomplete notification", http.StatusBadRequest)
		return
	}
	body, _ := json.Marshal(n)
	in.add("webhook", string(body))
	w.WriteHeader(http.StatusNoContent)
}

func (in *devInbox) telegram(w http.ResponseWriter, r *http.Request) {
	var m struct {
		Chat json.RawMessage `json:"chat_id"`
		Text string          `json:"text"`
	}
	if !receiveJSON(w, r, &m, 32768) {
		return
	}
	if len(m.Chat) == 0 || string(m.Chat) == "null" || m.Text == "" || len(m.Text) > 4096 {
		http.Error(w, "invalid simulated Telegram message", http.StatusBadRequest)
		return
	}
	in.add("telegram", m.Text)
	replyJSON(w, map[string]any{"ok": true, "result": map[string]int{"message_id": 1}})
}
