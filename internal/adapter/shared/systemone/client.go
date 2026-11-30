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
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/serviceurl"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Deadline bounds one Ask, every attempt and wait included.
const Deadline = 20 * time.Second

// minAttempt is the least time an attempt is given: a retry that would
// leave less of Deadline is not made.
const minAttempt = 2 * time.Second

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

	// now and sleep are the clock; nil is the real one. Tests set them.
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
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

// noRedirect is the default client: it pins localhost to loopback and hands a redirect back as the answer.
var noRedirect = &http.Client{
	Transport:     serviceurl.NewTransport(),
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Ask asks whether instructions hold of state, with model. It tries at most
// three times within Deadline, as retry.go says. An error after the judge
// answered 200 still carries the Answer's Usage, since the question was
// billed. A cancelled ctx returns its error at once; the rest are worded
// errs errors that quote nothing the judge sent, so none can hold the key.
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
	now, sleep := c.clock()
	deadline := now().Add(Deadline)
	estimate := budget.Estimate(len(state) + len(instructions))
	for attempt := 1; ; attempt++ {
		rep, sent, err := c.send(ctx, key, body)
		var wait time.Duration
		switch {
		case err != nil && (sent || attempt == maxAttempts):
			return Answer{}, failed(parent, ctx, err)
		case err != nil:
			wait = backoff(attempt, 0)
		case rep.status == http.StatusOK:
			return decode(rep, estimate)
		case !retryable(rep.status) || attempt == maxAttempts:
			return Answer{}, c.refusal(rep, attempt)
		default:
			wait = backoff(attempt, rep.retryAfter)
		}
		if deadline.Sub(now())-wait < minAttempt {
			if err != nil {
				return Answer{}, failed(parent, ctx, err)
			}
			return Answer{}, c.refusal(rep, attempt)
		}
		if err := sleep(ctx, wait); err != nil {
			return Answer{}, failed(parent, ctx, err)
		}
	}
}

// clock returns the client's clock, the real one unless a test set it.
func (c Client) clock() (func() time.Time, func(context.Context, time.Duration) error) {
	now, sleep := c.now, c.sleep
	if now == nil {
		now = time.Now
	}
	if sleep == nil {
		sleep = func(ctx context.Context, d time.Duration) error {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		}
	}
	return now, sleep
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
	port.ProviderHTTPAttempt(req.Context())
	res, err := hc.Do(req)
	if err != nil {
		return reply{}, conn.Load(), err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		// A 429 explicitly refused the request. Its headers still govern the
		// retry even if its optional explanation was cut short.
		if res.StatusCode != http.StatusTooManyRequests || ctx.Err() != nil {
			return reply{}, true, err
		}
		b = nil
	}
	return reply{status: res.StatusCode, body: b[:min(len(b), maxBody)], tooLarge: len(b) > maxBody,
		retryAfter: retryAfter(res.Header.Get("Retry-After"), time.Now())}, true, nil
}

// failed words an attempt that got no answer: the caller's own
// cancellation is returned as it is, the rest is unavailable. No text of
// err is quoted, since a transport error can hold bytes the judge sent.
func failed(parent, ctx context.Context, err error) error {
	switch {
	case parent.Err() != nil:
		return fmt.Errorf("systemone: the question was cancelled: %w", context.Cause(parent))
	case ctx.Err() != nil:
		return errors.Join(ctx.Err(), errs.Unavailable("The judge did not answer", fmt.Sprintf("no answer within %v", Deadline)))
	}
	if _, ok := errors.AsType[*net.DNSError](err); ok {
		return errs.Unavailable("The judge did not answer", "its address did not resolve")
	}
	if op, ok := errors.AsType[*net.OpError](err); ok && op.Op == "dial" {
		return errs.Unavailable("The judge did not answer", "the connection could not be made")
	}
	return errs.Unavailable("The judge did not answer", "the connection failed before an answer")
}

// refusal words a status other than 200, after attempts attempts, by the
// status line alone: nothing the judge wrote is quoted.
func (c Client) refusal(rep reply, attempts int) error {
	line := strings.TrimSpace(fmt.Sprintf("%d %s", rep.status, http.StatusText(rep.status)))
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
	return errs.Unavailable("The judge did not answer", line)
}
