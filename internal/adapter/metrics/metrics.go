// Package metrics reads Tetragon's Prometheus metrics: what each stage on
// the way from the kernel to the gRPC listeners received and lost, and the
// agent's process cache. The names are those the lab's Tetragon v1.8.0
// serves (testdata/metrics-v1.8.0.txt, docs/research/tetragon-operations.md).
package metrics

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

const (
	// deadline bounds one scrape, the connection and the body included.
	deadline = 3 * time.Second
	// maxBody is the most of an answer that is read; a whole scrape of the
	// lab's agent is about 300 kB.
	maxBody = 4 << 20
	// title is the problem's title when a scrape fails.
	title = "Tetragon's metrics did not answer"
)

// The metrics read, by stage. A metric Tetragon does not serve reads 0:
// a labelled counter, such as the missed events, appears only once it rose.
const (
	ringReceived  = "tetragon_observer_ringbuf_events_received_total"
	ringLost      = "tetragon_observer_ringbuf_events_lost_total"
	bpfMissed     = "tetragon_bpf_missed_events_total"
	queueReceived = "tetragon_observer_ringbuf_queue_events_received_total"
	queueLost     = "tetragon_observer_ringbuf_queue_events_lost_total"
	incomplete    = "tetragon_events_missing_process_info_total"
	overflowed    = "tetragon_notify_overflowed_events_total"
	cacheSize     = "tetragon_process_cache_size"
	cacheCapacity = "tetragon_process_cache_capacity"
	cacheEvicted  = "tetragon_process_cache_evictions_total"
)

// Meter reads Tetragon's metrics at one URL. It is safe for concurrent use.
type Meter struct {
	url    string
	client *http.Client
}

var _ port.LossMeter = (*Meter)(nil)

// New returns the meter of rawURL, which must be http on a loopback host
// (localhost, 127.0.0.0/8 or ::1) without a user, a query or a fragment;
// anything else is errs.ErrInvalid and nothing is dialled. A nil client
// means a new one. Redirects are never followed, so a scrape cannot be sent
// off the loopback host.
func New(rawURL string, client *http.Client) (*Meter, error) {
	if !loopbackHTTP(rawURL) {
		return nil, fmt.Errorf("Tetragon's metrics must be an http URL on a loopback host, such as http://127.0.0.1:2112/metrics: %w", errs.ErrInvalid)
	}
	c := &http.Client{}
	if client != nil {
		copied := *client
		c = &copied
	}
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	switch t := c.Transport.(type) {
	case nil:
		c.Transport = loopbackTransport(&http.Transport{})
	case *http.Transport:
		c.Transport = loopbackTransport(t)
	}
	return &Meter{url: rawURL, client: c}, nil
}

// errOffLoopback is the failure of a connection that reached another host.
var errOffLoopback = errors.New("the connection did not stay on loopback")

// loopbackTransport is base, never through a proxy, whose every connection
// must reach a loopback address: a name such as localhost is resolved by
// the system, which a hostile /etc/hosts could point elsewhere. The default
// dialer refuses such a peer before it connects (loopbackOnly), and every
// connection, whoever dialled it, is checked again once it is open.
func loopbackTransport(base *http.Transport) *http.Transport {
	t := base.Clone()
	t.Proxy = nil
	dial := t.DialContext
	if dial == nil {
		dial = (&net.Dialer{Timeout: deadline, Control: loopbackOnly}).DialContext
	}
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		if tcp, ok := conn.RemoteAddr().(*net.TCPAddr); !ok || !tcp.IP.IsLoopback() {
			_ = conn.Close()
			return nil, errOffLoopback
		}
		return conn, nil
	}
	return t
}

// loopbackOnly is a net.Dialer's Control: it refuses to connect to any
// address but a loopback IP.
func loopbackOnly(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
		return errOffLoopback
	}
	return nil
}

// Loss scrapes the metrics once, within 3 seconds. Any failure, a status
// other than 200 included, is an errs.Unavailable that says what went wrong.
func (m *Meter) Loss(ctx context.Context) (health.Loss, error) {
	ctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	families, err := m.scrape(ctx)
	if err != nil {
		return health.Loss{}, errs.Unavailable(title, fmt.Sprintf("%s: %v", m.url, err))
	}
	v := func(name string) uint64 { return sum(families[name]) }
	return health.Loss{
		Readings: []health.Reading{
			{Stage: health.StageRingBuffer, Passed: v(ringReceived), Lost: v(ringLost) + v(bpfMissed)},
			{Stage: health.StageAgentQueue, Passed: v(queueReceived), Lost: v(queueLost)},
			{Stage: health.StageProcessData, Passed: v(incomplete)},
			{Stage: health.StageStream, Lost: v(overflowed)},
		},
		Cache: health.Cache{Size: v(cacheSize), Capacity: v(cacheCapacity), Evictions: v(cacheEvicted)},
	}, nil
}

// scrape GETs the metrics and parses them as the text exposition format.
func (m *Meter) scrape(ctx context.Context) (map[string]*dto.MetricFamily, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/plain;version=0.0.4")
	resp, err := m.client.Do(req)
	if err != nil {
		switch {
		case ctx.Err() != nil:
			return nil, errors.New("no answer within 3 seconds")
		case errors.Is(err, errOffLoopback):
			return nil, errOffLoopback
		}
		return nil, errors.New("the connection failed; is Tetragon's metrics-server on?")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("it answered %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, errors.New("the answer broke off")
	}
	if len(body) > maxBody {
		return nil, fmt.Errorf("the answer is larger than %d MiB", maxBody>>20)
	}
	parser := expfmt.NewTextParser(model.UTF8Validation)
	families, err := parser.TextToMetricFamilies(bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("the answer is not Prometheus metrics")
	}
	return families, nil
}

// sum adds every series of f: a counter, a gauge or an untyped value. A
// value below zero or not a number counts as zero.
func sum(f *dto.MetricFamily) uint64 {
	if f == nil {
		return 0
	}
	var total float64
	for _, m := range f.GetMetric() {
		var x float64
		switch {
		case m.Counter != nil:
			x = m.GetCounter().GetValue()
		case m.Gauge != nil:
			x = m.GetGauge().GetValue()
		case m.Untyped != nil:
			x = m.GetUntyped().GetValue()
		}
		if x > 0 && !math.IsInf(x, 0) {
			total += x
		}
	}
	if total >= math.MaxUint64 {
		return math.MaxUint64
	}
	return uint64(total)
}

// loopbackHTTP reports whether raw is http on a loopback host, with a port
// or none, and without a user, a query or a fragment.
func loopbackHTTP(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#") {
		return false
	}
	host := u.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
