package alertdelivery

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/serviceurl"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *Sink) sendSlack(ctx context.Context, d alert.Destination, n alert.Notification) error {
	payload := map[string]any{
		"text": notificationText(n),
		"blocks": []map[string]any{
			{
				"type": "section",
				"text": map[string]string{
					"type": "mrkdwn",
					"text": fmt.Sprintf("*Ometsuke alert* (`%s`)\n*Kind:* %s\n*Severity:* %s\n*Observed:* %s",
						n.ID[:min(len(n.ID), 12)], ledger.SignalTitle(n.Kind), ledger.SignalSeverity(n.Kind).String(), n.ObservedAt.UTC().Format(time.RFC3339)),
				},
			},
		},
	}
	return s.postJSON(ctx, d.SlackWebhookURL, "", payload)
}

func (s *Sink) sendPagerDuty(ctx context.Context, d alert.Destination, n alert.Notification) error {
	endpoint := d.PagerDutyEndpoint
	if endpoint == "" {
		endpoint = "https://" + alert.PagerDutyHost + "/v2/enqueue"
	}
	sev := "warning"
	if ledger.SignalSeverity(n.Kind) >= ledger.SeverityHigh {
		sev = "critical"
	}
	payload := map[string]any{
		"routing_key":  d.PagerDutyRoutingKey,
		"event_action": "trigger",
		"dedup_key":    n.ID,
		"payload": map[string]any{
			"summary":   fmt.Sprintf("Ometsuke: %s (%s)", ledger.SignalTitle(n.Kind), n.Kind),
			"source":    "ometsuke",
			"severity":  sev,
			"timestamp": n.ObservedAt.UTC().Format(time.RFC3339Nano),
			"custom_details": map[string]any{
				"alert_id": n.ID,
				"kind":     string(n.Kind),
			},
		},
	}
	return s.postJSON(ctx, endpoint, "", payload)
}

func (s *Sink) sendOTLP(ctx context.Context, d alert.Destination, n alert.Notification) error {
	nanos := strconv.FormatInt(n.ObservedAt.UTC().UnixNano(), 10)
	sevText := ledger.SignalSeverity(n.Kind).String()
	payload := map[string]any{
		"resourceLogs": []map[string]any{{
			"resource": map[string]any{
				"attributes": []map[string]any{
					{"key": "service.name", "value": map[string]string{"stringValue": "ometsuke"}},
				},
			},
			"scopeLogs": []map[string]any{{
				"logRecords": []map[string]any{{
					"timeUnixNano": nanos,
					"severityText": sevText,
					"body":         map[string]string{"stringValue": notificationText(n)},
					"attributes": []map[string]any{
						{"key": "ometsuke.alert.id", "value": map[string]string{"stringValue": n.ID}},
						{"key": "ometsuke.alert.kind", "value": map[string]string{"stringValue": string(n.Kind)}},
					},
				}},
			}},
		}},
	}
	return s.postJSON(ctx, d.OTLPEndpoint, d.OTLPBearerToken, payload)
}

func (s *Sink) sendSyslog(ctx context.Context, d alert.Destination, n alert.Notification) error {
	addr := net.JoinHostPort(d.SyslogHost, strconv.Itoa(d.SyslogPort))
	dialer := serviceurl.SafeDialer(deliveryTimeout)
	var conn net.Conn
	var err error
	if d.SyslogTLS {
		conn, err = (&tls.Dialer{
			NetDialer: dialer,
			Config:    &tls.Config{MinVersion: tls.VersionTLS12, ServerName: d.SyslogHost},
		}).DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("syslog dial failed")
	}
	defer conn.Close()
	stopCancel := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stopCancel()
	_ = conn.SetDeadline(time.Now().Add(deliveryTimeout))
	host, _ := os.Hostname()
	if host == "" {
		host = "-"
	}
	line := formatSyslogRFC5424(host, n) + "\n"
	_, err = conn.Write([]byte(line))
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func formatSyslogRFC5424(host string, n alert.Notification) string {
	// Facility 10 (security/auth) * 8 + severity 4 (warning) or 2 (critical).
	pri := 84
	if ledger.SignalSeverity(n.Kind) >= ledger.SeverityHigh {
		pri = 82
	}
	return fmt.Sprintf("<%d>1 %s %s ometsuke - alert [ometsuke@0 id=%q kind=%q severity=%q] %s",
		pri, n.ObservedAt.UTC().Format(time.RFC3339), host, n.ID, string(n.Kind),
		ledger.SignalSeverity(n.Kind).String(), ledger.SignalTitle(n.Kind))
}

func (s *Sink) postJSON(ctx context.Context, endpoint, bearer string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("delivery request could not be constructed")
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("delivery request failed")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("delivery endpoint returned %d", resp.StatusCode)
	}
	return nil
}
