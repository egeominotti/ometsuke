package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

var labHTTP = &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func exchange(ctx context.Context, method, endpoint string, body, dst any, token string) error {
	var payload bytes.Buffer
	if body != nil {
		if err := writeJSON(&payload, body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, &payload)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Origin", localAPI)
		req.Header.Set("Ometsuke-Token", token)
	}
	resp, err := labHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s returned HTTP %d", method, req.URL.Path, resp.StatusCode)
	}
	if dst == nil {
		return nil
	}
	limit := int64(4 << 20)
	if endpoint == mockURL+"/inbox" {
		limit = 32 << 20 // Up to 256 bounded messages with JSON escaping.
	}
	return json.NewDecoder(io.LimitReader(resp.Body, limit)).Decode(dst)
}

func operatorToken() (string, error) {
	if key := currentGatewayKey(linkPath); key != "" {
		return key, nil
	}
	return "", errors.New("the private operator link is unavailable; wait for the console health check")
}

func connected(ctx context.Context) error {
	var agent apitypes.Agent
	if err := exchange(ctx, "GET", localAPI+"/api/v1/agent", nil, &agent, ""); err != nil {
		return err
	}
	if agent.State != "connected" {
		return fmt.Errorf("waiting for the simulated agent: %s", agent.State)
	}
	return nil
}

func overview(ctx context.Context) (apitypes.AlertOverview, error) {
	var page apitypes.AlertOverview
	err := exchange(ctx, "GET", localAPI+"/api/v1/alerts", nil, &page, "")
	if err == nil && (page.Channels == nil || len(*page.Channels) < 3) {
		err = errors.New("expected at least three alert channels")
	}
	return page, err
}

func initialize(ctx context.Context) error {
	page, err := overview(ctx)
	if err != nil {
		return err
	}
	token, err := operatorToken()
	if err != nil {
		return err
	}
	destinations := map[apitypes.AlertChannel]map[string]any{
		"webhook":  {"webhook_url": mockURL + "/webhook"},
		"email":    {"smtp_host": "127.0.0.1", "smtp_port": 2525, "smtp_mode": "loopback", "from": "ometsuke@example.test", "to": "developer@example.test"},
		"telegram": {"bot_token": demoBotToken, "chat_id": "-10042"},
	}
	applied := 0
	for _, channel := range *page.Channels {
		// Every operator edit, including an intentional removal, changes this revision.
		if channel.Revision != "initial" || channel.Configured {
			continue
		}
		input := destinations[channel.Channel]
		if input == nil {
			continue
		}
		input["enabled"], input["expected_revision"] = true, channel.Revision
		if err := exchange(ctx, "PUT", localAPI+"/api/v1/alerts/channels/"+string(channel.Channel), input, nil, token); err != nil {
			return err
		}
		applied++
	}
	fmt.Printf("%d fresh local notification channels configured.\n", applied)
	const marker = state + "/.development-setup-complete"
	if applied == 0 {
		if _, err := os.Stat(marker); err == nil {
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := smoke(ctx); err != nil {
		return err
	}
	return os.WriteFile(marker, []byte("verified\n"), 0o600)
}

func awaitRecorded(parent context.Context, at time.Time) (emission, error) {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		page, err := overview(ctx)
		if err != nil {
			return emission{}, err
		}
		for _, row := range page.Alerts {
			if row.Kind == "temporary-exec" && row.ObservedAt.Equal(at) {
				return emission{ObservedAt: at, ID: row.ID}, nil
			}
		}
		select {
		case <-ctx.Done():
			return emission{}, ctx.Err()
		case <-tick.C:
		}
	}
}

func smoke(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	page, err := overview(ctx)
	if err != nil {
		return err
	}
	localChannels := map[apitypes.AlertChannel]bool{"webhook": true, "email": true, "telegram": true}
	for _, c := range *page.Channels {
		if !localChannels[c.Channel] {
			continue
		}
		if !c.Enabled || !c.Configured {
			return fmt.Errorf("the smoke check requires %s to be configured and enabled", c.Channel)
		}
	}
	if err := connected(ctx); err != nil {
		return err
	}
	var event emission
	if err := exchange(ctx, "POST", mockURL+"/emit", nil, &event, ""); err != nil {
		return err
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		page, err := overview(ctx)
		if err != nil {
			return err
		}
		for _, row := range page.Alerts {
			if row.ID != event.ID || row.Deliveries == nil {
				continue
			}
			var received []inboxEntry
			if err := exchange(ctx, "GET", mockURL+"/inbox", nil, &received, ""); err != nil {
				return err
			}
			if confirmed(row, received) {
				fmt.Fprintln(os.Stdout, "Alert", row.ID, "delivered to webhook, email and Telegram. All three local receivers recorded the same ID.")
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return errors.New("the synthetic event did not reach all three local receivers within 30 seconds; inspect /alerts and /lab inbox")
		case <-ticker.C:
		}
	}
}

func confirmed(row apitypes.AlertRecord, received []inboxEntry) bool {
	seen := make(map[string]bool)
	for _, r := range received {
		if strings.Contains(r.Text, row.ID) {
			seen[r.Channel] = true
		}
	}
	status := make(map[apitypes.AlertChannel]bool)
	for _, r := range *row.Deliveries {
		status[r.Channel] = r.State == "delivered" && r.Attempts > 0 && seen[string(r.Channel)]
	}
	return status["webhook"] && status["email"] && status["telegram"]
}
