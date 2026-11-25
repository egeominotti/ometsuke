// Package tetragon reads a live Tetragon agent over its gRPC API, on the
// agent's Unix socket. The API has no authentication, so the agent is only
// ever reached on a local socket.
package tetragon

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

const (
	// title heads every error about reaching the agent.
	title = "Tetragon did not answer"
	// probeTimeout bounds the plain connection that tells why a socket
	// cannot be used.
	probeTimeout = 2 * time.Second
	// callTimeout bounds every call that is not a stream.
	callTimeout = 5 * time.Second
	// maxMessage is the largest message the client takes. tetra's
	// --max-recv-size defaults to 10 MiB (pkg/defaults/defaults.go at
	// v1.8.0); this leaves room above it for a large event.
	maxMessage = 16 << 20
)

// Dialer opens connections to a Tetragon agent. It implements
// port.AgentDialer. Filter, when set, is a CEL expression Tetragon applies
// to the events it sends; a nil Log means slog.Default().
type Dialer struct {
	Filter string
	Log    *slog.Logger
}

// Client is one connection to a Tetragon agent. It implements port.Agent.
type Client struct {
	conn   *grpc.ClientConn
	api    tetragon.FineGuidanceSensorsClient
	filter string
	log    *slog.Logger

	closed    atomic.Bool
	closeOnce sync.Once

	received, rateLimited, throttled, skipped, refused atomic.Uint64
}

var _ port.AgentDialer = Dialer{}

// Dial connects to the agent at addr, "unix://" and an absolute path, and
// asks it for its version. It does not retry: whoever dials owns
// reconnecting.
func (d Dialer) Dial(ctx context.Context, addr string) (port.Agent, error) {
	path, err := health.SocketPath(addr)
	if err != nil {
		return nil, err
	}
	if err := probe(ctx, path); err != nil {
		return nil, err
	}
	conn, err := grpc.NewClient("unix://"+path,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(maxMessage)))
	if err != nil {
		return nil, errs.Unavailable(title, "could not connect to "+path+": "+err.Error())
	}
	log := d.Log
	if log == nil {
		log = slog.Default()
	}
	c := &Client{conn: conn, api: tetragon.NewFineGuidanceSensorsClient(conn), filter: d.Filter, log: log}
	v, err := c.version(ctx)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	log.Info("tetragon: connected", "socket", path, "version", v)
	return c, nil
}

// probe opens the socket once without gRPC, to tell apart a socket that is
// missing, one nobody listens on and one the account may not open.
func probe(ctx context.Context, path string) error {
	conn, err := (&net.Dialer{Timeout: probeTimeout}).DialContext(ctx, "unix", path)
	if err == nil {
		return conn.Close()
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return errs.Unavailable(title, "no socket at "+path+": is Tetragon running?")
	case errors.Is(err, fs.ErrPermission):
		return errs.Unavailable(title, "the account running Ometsuke may not open "+path+": add it to the socket's group, or run Ometsuke as root")
	case errors.Is(err, syscall.ECONNREFUSED):
		return errs.Unavailable(title, "nothing is listening at "+path)
	default:
		return errs.Unavailable(title, "could not open "+path+": "+err.Error())
	}
}

// version asks the agent for its version.
func (c *Client) version(ctx context.Context) (string, error) {
	ctx, cancel, budget := bounded(ctx)
	defer cancel()
	v, err := c.api.GetVersion(ctx, &tetragon.GetVersionRequest{})
	if err != nil {
		return "", c.callError("GetVersion", err, budget)
	}
	return v.GetVersion(), nil
}

// Stream reports what this connection's streams carried since it opened.
func (c *Client) Stream() health.Stream {
	return health.Stream{
		Received:    c.received.Load(),
		RateLimited: c.rateLimited.Load(),
		Throttled:   c.throttled.Load(),
		Skipped:     c.skipped.Load(),
		Refused:     c.refused.Load(),
	}
}

// Close ends the connection and every stream open on it. Closing twice is
// harmless.
func (c *Client) Close() error {
	var err error
	c.closeOnce.Do(func() {
		c.closed.Store(true)
		err = c.conn.Close()
	})
	return err
}

// closedError answers a call on a closed connection.
func closedError() error { return errs.Unavailable(title, "the connection is closed") }

// bounded gives a call at most callTimeout, less when ctx ends sooner, and
// returns the time the call was given.
func bounded(ctx context.Context) (context.Context, context.CancelFunc, time.Duration) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	deadline, _ := ctx.Deadline()
	return ctx, cancel, deadline.Sub(start)
}

// callError words the failure of call, which was given budget, as an
// errs.Unavailable.
func (c *Client) callError(call string, err error, budget time.Duration) error {
	if c.closed.Load() {
		return closedError()
	}
	st := status.Convert(err)
	switch st.Code() {
	case codes.DeadlineExceeded:
		return errs.Unavailable(title, call+" did not answer within "+budget.Round(time.Millisecond).String())
	case codes.Canceled:
		return errs.Unavailable(title, call+" was cancelled")
	case codes.Unavailable:
		return errs.Unavailable(title, call+": the agent is not reachable: "+st.Message())
	default:
		return errs.Unavailable(title, call+" failed: "+st.Message())
	}
}
