// Package tetragontest serves a fake of Tetragon's gRPC API on a Unix
// socket. It is the only fake of the wire: the adapter's tests, the
// end-to-end tests and the faketetragon process all run on it.
package tetragontest

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	_ "google.golang.org/protobuf/types/known/structpb"   // the Any values of the capture's conf
	_ "google.golang.org/protobuf/types/known/wrapperspb" // the Any values of the capture's conf
)

// capturePath is the capture of GetInfo on the lab VM, from the module root.
const capturePath = "testdata/tetragon/info.json"

// Options configures a Server.
type Options struct {
	// Recording is Tetragon's JSON export, one event per line, that every
	// GetEvents stream sends first, again on each new stream. Empty sends
	// nothing.
	Recording string
	// Info is GetInfo's answer; nil answers the capture (Capture).
	Info *tetragon.GetInfoResponse
	// Version is GetVersion's answer; empty answers Info's version.
	Version string
	// Health is GetHealth's answer; nil answers running, as Tetragon v1.8.0
	// does once it is ready (pkg/health).
	Health *tetragon.GetHealthStatusResponse
	// EndAfterRecording ends each GetEvents stream with OK once it sent the
	// recording. Otherwise the stream stays open for Send and Break.
	EndAfterRecording bool
	// RefuseFilter, when set, makes every GetEvents request whose allow
	// list holds this CEL expression fail with UNKNOWN before any event, as
	// Tetragon does with a filter it cannot compile.
	RefuseFilter string
	// PolicySchema reads policy text for the in-memory policy calls.
	PolicySchema port.PolicySchema
	// PoliciesDir contains optional YAML fixtures to preload in watch mode.
	PoliciesDir string
}

// Server is a running fake of FineGuidanceSensors.
type Server struct {
	socket    string
	recording []*tetragon.GetEventsResponse
	info      *tetragon.GetInfoResponse
	version   string
	health    *tetragon.GetHealthStatusResponse
	ending    bool
	refuse    string
	grpc      *grpc.Server
	done      chan struct{}
	stopOnce  sync.Once
	policies  *porttest.Agent
	holds     map[string]<-chan struct{}

	mu       sync.Mutex
	streams  map[*stream]struct{}
	requests []*tetragon.GetEventsRequest
}

// Serve starts a fake on the Unix socket at socket until ctx ends or Stop is
// called. It fails if the recording cannot be read or a line of it does not
// parse, or if the socket cannot be listened on.
func Serve(ctx context.Context, socket string, o Options) (*Server, error) {
	s := &Server{
		socket:  socket,
		version: o.Version,
		health:  o.Health,
		ending:  o.EndAfterRecording,
		refuse:  o.RefuseFilter,
		done:    make(chan struct{}),
		streams: map[*stream]struct{}{},
	}
	s.policies = porttest.NewAgent()
	s.policies.SetPolicySchema(o.PolicySchema)
	if err := s.preloadPolicies(ctx, o); err != nil {
		return nil, err
	}
	s.holds = make(map[string]<-chan struct{})
	var err error
	if s.info = o.Info; s.info == nil {
		if s.info, err = Capture(); err != nil {
			return nil, err
		}
	}
	if s.version == "" {
		s.version = s.info.GetVersion()
	}
	if o.Recording != "" {
		if s.recording, err = readRecording(o.Recording); err != nil {
			return nil, err
		}
	}
	l, err := net.Listen("unix", socket)
	if err != nil {
		return nil, fmt.Errorf("tetragontest: %w", err)
	}
	s.grpc = grpc.NewServer()
	tetragon.RegisterFineGuidanceSensorsServer(s.grpc, service{s: s})
	go func() {
		defer close(s.done)
		_ = s.grpc.Serve(l)
	}()
	go func() {
		select {
		case <-ctx.Done():
			s.Stop()
		case <-s.done:
		}
	}()
	return s, nil
}

// Start serves a fake on a Unix socket in a new temporary directory until
// the test ends. The directory is not t.TempDir, whose path can be longer
// than a socket path may be on macOS.
func Start(t testing.TB, o Options) *Server {
	t.Helper()
	dir, err := os.MkdirTemp("", "tetragontest")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	s, err := Serve(context.Background(), filepath.Join(dir, "tetragon.sock"), o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)
	return s
}

// Addr is the address to dial: "unix://" and the socket's path.
func (s *Server) Addr() string { return "unix://" + s.socket }

// Stop ends every stream and call, closes the socket and removes it. It
// returns once the server has stopped; stopping twice is harmless.
func (s *Server) Stop() {
	s.stopOnce.Do(s.grpc.Stop)
	s.Wait()
}

// Wait returns once the server has stopped.
func (s *Server) Wait() { <-s.done }

// Capture reads the capture of GetInfo on the lab VM,
// testdata/tetragon/info.json, from the module that holds the working
// directory.
func Capture() (*tetragon.GetInfoResponse, error) {
	root, err := moduleRoot()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(root, capturePath))
	if err != nil {
		return nil, fmt.Errorf("tetragontest: read the capture: %w", err)
	}
	info := &tetragon.GetInfoResponse{}
	if err := protojson.Unmarshal(b, info); err != nil {
		return nil, fmt.Errorf("tetragontest: parse %s: %w", capturePath, err)
	}
	return info, nil
}

// moduleRoot is the nearest directory above the working directory, or the
// working directory itself, that holds the capture.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("tetragontest: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, capturePath)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("tetragontest: no " + capturePath + " above the working directory")
		}
		dir = parent
	}
}

// service implements FineGuidanceSensors for s. The calls this file does not
// answer are in events.go and policies.go; the rest are UNIMPLEMENTED.
type service struct {
	tetragon.UnimplementedFineGuidanceSensorsServer
	s *Server
}

func (v service) GetVersion(context.Context, *tetragon.GetVersionRequest) (*tetragon.GetVersionResponse, error) {
	return &tetragon.GetVersionResponse{Version: v.s.version}, nil
}

func (v service) GetInfo(context.Context, *tetragon.GetInfoRequest) (*tetragon.GetInfoResponse, error) {
	return proto.CloneOf(v.s.info), nil
}

func (v service) GetHealth(context.Context, *tetragon.GetHealthStatusRequest) (*tetragon.GetHealthStatusResponse, error) {
	if v.s.health != nil {
		return proto.CloneOf(v.s.health), nil
	}
	return &tetragon.GetHealthStatusResponse{HealthStatus: []*tetragon.HealthStatus{{
		Event:   tetragon.HealthStatusType_HEALTH_STATUS_TYPE_STATUS,
		Status:  tetragon.HealthStatusResult_HEALTH_STATUS_RUNNING,
		Details: "running",
	}}}, nil
}
