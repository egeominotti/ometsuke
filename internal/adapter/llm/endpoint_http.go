package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/serviceurl"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const wireLimit = 1 << 20

var endpointHTTP = &http.Client{
	Transport:     &http.Transport{DialContext: dialEndpoint, ForceAttemptHTTP2: true, TLSHandshakeTimeout: 10 * time.Second, IdleConnTimeout: 90 * time.Second, MaxIdleConns: 16, MaxResponseHeaderBytes: 64 << 10},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func dialEndpoint(ctx context.Context, network, address string) (net.Conn, error) {
	// A plain HTTP localhost credential must stay on loopback even on hosts
	// whose name resolver has a custom entry for localhost.
	d := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	host, port, err := net.SplitHostPort(address)
	if err == nil && strings.EqualFold(host, "localhost") {
		conn, err4 := d.DialContext(ctx, network, net.JoinHostPort("127.0.0.1", port))
		if err4 == nil || ctx.Err() != nil {
			return conn, err4
		}
		conn6, err6 := d.DialContext(ctx, network, net.JoinHostPort("::1", port))
		if err6 == nil {
			return conn6, nil
		}
		return nil, err4
	}
	return d.DialContext(ctx, network, address)
}

func (e *endpoint) post(ctx context.Context, path string, body any) ([]byte, error) {
	base, ok := serviceurl.Base(e.baseURL)
	if !ok {
		return nil, errs.Invalid("The language model's address is refused", "Use HTTPS or a loopback HTTP endpoint without credentials, a query or a fragment.")
	}
	payload, err := json.Marshal(body)
	if err != nil || len(payload) > wireLimit {
		return nil, errs.Invalid("The model request is too large or invalid", "The request could not be sent.")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(payload))
	if err != nil {
		return nil, errs.Invalid("The language model's address is refused", "Check the configured endpoint.")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if e.protocol == "anthropic" {
		req.Header.Set("anthropic-version", "2023-06-01")
	}
	if e.key != nil {
		if key := e.key(); key != "" {
			switch e.protocol {
			case "gemini":
				req.Header.Set("x-goog-api-key", key)
			case "anthropic":
				req.Header.Set("x-api-key", key)
			default:
				req.Header.Set("Authorization", "Bearer "+key)
			}
		}
	}
	port.ProviderHTTPAttempt(req.Context())
	resp, err := endpointHTTP.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errs.Unavailable("The language model did not answer", "Check the configured endpoint.")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errs.Unavailable("The language model did not answer", fmt.Sprintf("The endpoint returned HTTP %d.", resp.StatusCode))
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, wireLimit+1))
	if err != nil || len(raw) > wireLimit {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errs.Unavailable("The language model response could not be read", "The whole answer was discarded.")
	}
	return raw, nil
}
