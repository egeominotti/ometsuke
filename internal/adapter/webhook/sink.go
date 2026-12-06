// Package webhook delivers anomaly notifications to the configured destination.
package webhook

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/serviceurl"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type Sink struct{ client *http.Client }

func New() *Sink {
	return &Sink{client: &http.Client{
		Timeout:       5 * time.Second,
		Transport:     serviceurl.NewTransport(),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (s *Sink) Send(ctx context.Context, destination string, n alert.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := alert.DestinationHost(destination); err != nil {
		return err
	}
	body, err := json.Marshal(struct {
		ID         string            `json:"id"`
		Kind       ledger.SignalKind `json:"kind"`
		Severity   string            `json:"severity"`
		ObservedAt time.Time         `json:"observed_at"`
	}{n.ID, n.Kind, ledger.SignalSeverity(n.Kind).String(), n.ObservedAt})
	if err != nil {
		return errors.New("cannot encode notification")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, destination, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid webhook request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", n.ID)
	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("webhook request failed")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	return nil
}
