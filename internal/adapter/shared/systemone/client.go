// Package systemone is the client of the System One wire that both judges
// speak, TypeSafe's jev and Liquid AI's decision models: one yes/no
// question about a state, answered with a probability. The judges differ
// by address, key and name only.
package systemone

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"sync/atomic"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Deadline bounds one Ask, every attempt and wait included.
const Deadline = 20 * time.Second

// maxBody is the most bytes of an answer read.
const maxBody = 1 << 20

// question is the name of the one question Ask sends.
const question = "q"

// Client asks questions at URL, the full address of the systemone
// endpoint, with the key Key returns. KeyName is the variable the key
// comes from, named when the judge refuses it. HTTP is the client to use;
// nil uses one that never follows a redirect, so the key goes nowhere but
// URL.
type Client struct {
	URL     string
	Key     func() string
	KeyName string
	HTTP    *http.Client
}

// Answer is the probability that the answer is yes, the model that
// answered ("" when the judge did not say) and what the question is billed.
type Answer struct {
	Probability float64
	Model       string
	Usage       budget.Usage
}

type request struct {
	Model     string              `json:"model"`
	State     string              `json:"state"`
	Questions map[string]noulWire `json:"questions"`
}

type noulWire struct {
	Type         string `json:"type"`
	Instructions string `json:"instructions"`
}

// noRedirect is the default client: it hands a redirect back as the answer.
var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Ask asks whether instructions hold of state, with model. It tries at most
// three times within Deadline, as retry.go says. An error after the judge
// answered 200 still carries the Answer's Usage, since the question was
// billed. A cancelled ctx returns its error at once; the rest are worded
// errs errors, and none holds the key.
func (c Client) Ask(ctx context.Context, model, state, instructions string) (Answer, error) {
	key := ""
	if c.Key != nil {
		key = c.Key()
	}
	if key == "" {
		return Answer{}, errs.NotConfigured("The judge has no key", "Set "+c.KeyName)
	}
	body, err := json.Marshal(request{Model: model, State: state,
		Questions: map[string]noulWire{question: {Type: "noul", Instructions: instructions}}})
	if err != nil {
		return Answer{}, fmt.Errorf("systemone: encode the question: %w", err)
	}
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, Deadline)
	defer cancel()
	estimate := budget.Estimate(len(state) + len(instructions))
	for attempt := 1; ; attempt++ {
		rep, sent, err := c.send(ctx, key, body)
		var wait time.Duration
		switch {
		case err != nil && (sent || attempt == maxAttempts):
			return Answer{}, c.failed(parent, ctx, key, err)
		case err != nil:
			wait = backoff(attempt, 0)
		case rep.status == http.StatusOK:
			return decode(rep, estimate, key)
		case !retryable(rep.status) || attempt == maxAttempts:
			return Answer{}, c.refusal(rep, attempt, key)
		default:
			wait = backoff(attempt, rep.retryAfter)
		}
		if d, ok := ctx.Deadline(); ok && time.Until(d) < wait {
			if err != nil {
				return Answer{}, c.failed(parent, ctx, key, err)
			}
			return Answer{}, c.refusal(rep, attempt, key)
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return Answer{}, c.failed(parent, ctx, key, ctx.Err())
		case <-t.C:
		}
	}
}

// reply is what one attempt read.
type reply struct {
	status     int
	body       []byte
	tooLarge   bool
	retryAfter time.Duration
}

// send makes one attempt. sent reports that a connection was obtained, so
// the request may have reached the judge and must not be sent again.
func (c Client) send(ctx context.Context, key string, body []byte) (reply, bool, error) {
	var conn atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { conn.Store(true) }})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return reply{}, false, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = noRedirect
	}
	res, err := hc.Do(req)
	if err != nil {
		return reply{}, conn.Load(), err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return reply{}, true, err
	}
	return reply{status: res.StatusCode, body: b[:min(len(b), maxBody)], tooLarge: len(b) > maxBody,
		retryAfter: retryAfter(res.Header.Get("Retry-After"), time.Now())}, true, nil
}

// failed words an attempt that got no answer: the caller's own
// cancellation is returned as it is, the rest is unavailable.
func (c Client) failed(parent, ctx context.Context, key string, err error) error {
	switch {
	case parent.Err() != nil:
		return fmt.Errorf("systemone: the question was cancelled: %w", context.Cause(parent))
	case ctx.Err() != nil:
		return errs.Unavailable("The judge did not answer", fmt.Sprintf("no answer within %v", Deadline))
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		return errs.Unavailable("The judge did not answer", "the question was stopped")
	}
	return errs.Unavailable("The judge did not answer", excerpt(err.Error(), key))
}

// refusal words a status other than 200, after attempts attempts.
func (c Client) refusal(rep reply, attempts int, key string) error {
	line := fmt.Sprintf("%d %s", rep.status, http.StatusText(rep.status))
	if attempts > 1 {
		line += fmt.Sprintf(" after %d attempts", attempts)
	}
	switch {
	case rep.status == http.StatusBadRequest && tooManyTokens(rep.body):
		return errs.Invalid("The evidence is too long for the judge", "Send fewer entries or shorter values")
	case rep.status == http.StatusUnauthorized || rep.status == http.StatusForbidden:
		return errs.Unavailable("The judge refused the key", "Check "+c.KeyName)
	case rep.status == http.StatusTooManyRequests:
		return errs.Unavailable("The judge is rate limiting", line)
	}
	if text := excerpt(detail(rep.body), key); text != "" {
		line += ": " + text
	}
	return errs.Unavailable("The judge did not answer", line)
}
