package tetragon_test

import (
	"testing"

	api "github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
)

func TestInfoReturnsTheCapture(t *testing.T) {
	info, err := dial(t, tetragontest.Start(t, tetragontest.Options{}), tetragon.Dialer{}).Info(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	capture, err := tetragontest.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if info.Version != "v1.8.0" || !info.Running || info.Detail != "" {
		t.Errorf("Info = version %q running %v detail %q, want v1.8.0, running", info.Version, info.Running, info.Detail)
	}
	if len(info.Probes) != len(capture.GetProbes()) {
		t.Fatalf("%d probes, want the capture's %d", len(info.Probes), len(capture.GetProbes()))
	}
	for i, p := range capture.GetProbes() {
		got := info.Probes[i]
		if got.Name != p.GetName() || got.Enabled == nil || *got.Enabled != p.GetEnabled().GetValue() {
			t.Errorf("probe %d = %+v, want %s %v", i, got, p.GetName(), p.GetEnabled().GetValue())
		}
	}
	for key, want := range map[string]string{
		"export-filename":              "/var/log/tetragon/tetragon.log",
		"process-cache-size":           "65536",
		"export-rate-limit":            "-1",
		"enable-process-cred":          "false",
		"enable-cgtrackerid":           "true",
		"filter-environment-variables": "",
		"metrics-server":               "",
	} {
		if got, ok := info.Conf[key]; !ok || got != want {
			t.Errorf("Conf[%q] = %q (present %v), want %q", key, got, ok, want)
		}
	}
	if len(info.Conf) != len(capture.GetConf()) {
		t.Errorf("Conf has %d values, want the capture's %d", len(info.Conf), len(capture.GetConf()))
	}
}

func TestInfoPrintsEachConfValueAndLeavesOutWhatItCannotDecode(t *testing.T) {
	list, _ := structpb.NewList([]any{"a", 1.0, true})
	conf := []*api.GetInfoResponse_ConfVal{
		{Key: "double", Value: mustAny(t, wrapperspb.Double(0.5))},
		{Key: "list", Value: mustAny(t, list)},
		{Key: "uint", Value: mustAny(t, wrapperspb.UInt64(7))},
		{Key: "missing"},
		{Key: "unknown", Value: &anypb.Any{TypeUrl: "type.googleapis.com/no.Such", Value: []byte{1}}},
		{Key: "not-a-wrapper", Value: mustAny(t, &api.GetVersionResponse{Version: "x"})},
	}
	s := tetragontest.Start(t, tetragontest.Options{Info: &api.GetInfoResponse{Version: "v1.8.0", Conf: conf, Probes: []*api.GetInfoResponse_Probe{{Name: "unsaid"}}}})
	info, err := dial(t, s, tetragon.Dialer{}).Info(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"double": "0.5", "list": "a, 1, true", "uint": "7"}
	if len(info.Conf) != len(want) {
		t.Errorf("Conf = %q, want %q", info.Conf, want)
	}
	for k, v := range want {
		if info.Conf[k] != v {
			t.Errorf("Conf[%q] = %q, want %q", k, info.Conf[k], v)
		}
	}
	if len(info.Probes) != 1 || info.Probes[0].Enabled != nil {
		t.Errorf("Probes = %+v, want one whose state Tetragon did not say", info.Probes)
	}
}

func mustAny(t *testing.T, m proto.Message) *anypb.Any {
	t.Helper()
	a, err := anypb.New(m)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestInfoSaysWhyTetragonIsNotRunning(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Health: &api.GetHealthStatusResponse{HealthStatus: []*api.HealthStatus{{
		Event: api.HealthStatusType_HEALTH_STATUS_TYPE_STATUS, Status: api.HealthStatusResult_HEALTH_STATUS_INITIALIZING, Details: "initializing",
	}}}})
	info, err := dial(t, s, tetragon.Dialer{}).Info(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if info.Running || info.Detail != "initializing" {
		t.Errorf("Info = running %v detail %q, want not running, initializing", info.Running, info.Detail)
	}
}
