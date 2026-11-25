package tetragon

import (
	"context"
	"strconv"
	"strings"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Info asks the agent for its version, its information and its health, each
// call within 5 s.
func (c *Client) Info(ctx context.Context) (health.AgentInfo, error) {
	if c.closed.Load() {
		return health.AgentInfo{}, closedError()
	}
	v, err := c.version(ctx)
	if err != nil {
		return health.AgentInfo{}, err
	}
	ictx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	info, err := c.api.GetInfo(ictx, &tetragon.GetInfoRequest{})
	if err != nil {
		return health.AgentInfo{}, c.callError("GetInfo", err)
	}
	hctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	h, err := c.api.GetHealth(hctx, &tetragon.GetHealthStatusRequest{
		EventSet: []tetragon.HealthStatusType{tetragon.HealthStatusType_HEALTH_STATUS_TYPE_STATUS},
	})
	if err != nil {
		return health.AgentInfo{}, c.callError("GetHealth", err)
	}
	out := health.AgentInfo{Version: v, Probes: probes(info), Conf: conf(info)}
	out.Running, out.Detail = running(h)
	return out, nil
}

// probes keeps Tetragon's order; a probe without Enabled stays unsaid.
func probes(info *tetragon.GetInfoResponse) []health.Probe {
	out := make([]health.Probe, 0, len(info.GetProbes()))
	for _, p := range info.GetProbes() {
		probe := health.Probe{Name: p.GetName()}
		if e := p.GetEnabled(); e != nil {
			probe.Enabled = new(e.GetValue())
		}
		out = append(out, probe)
	}
	return out
}

// running reads the status entry of GetHealth: running, or not and why.
func running(h *tetragon.GetHealthStatusResponse) (bool, string) {
	for _, s := range h.GetHealthStatus() {
		if s.GetEvent() != tetragon.HealthStatusType_HEALTH_STATUS_TYPE_STATUS {
			continue
		}
		if s.GetStatus() == tetragon.HealthStatusResult_HEALTH_STATUS_RUNNING {
			return true, ""
		}
		if d := s.GetDetails(); d != "" {
			return false, d
		}
		return false, strings.ToLower(strings.TrimPrefix(s.GetStatus().String(), "HEALTH_STATUS_"))
	}
	return false, "Tetragon sent no health status"
}

// conf prints each configuration value. Tetragon v1.8.0 wraps a string,
// bool, int, float or duration in its wrapper type and a list of strings or
// ints in a ListValue (pkg/tetragoninfo encodeConf); a value it could not
// wrap is sent empty, and is left out with any other.
func conf(info *tetragon.GetInfoResponse) map[string]string {
	out := make(map[string]string, len(info.GetConf()))
	for _, cv := range info.GetConf() {
		if v, ok := printAny(cv.GetValue()); ok {
			out[cv.GetKey()] = v
		}
	}
	return out
}

func printAny(a *anypb.Any) (string, bool) {
	if a == nil {
		return "", false
	}
	m, err := a.UnmarshalNew()
	if err != nil {
		return "", false
	}
	switch v := m.(type) {
	case *wrapperspb.StringValue:
		return v.GetValue(), true
	case *wrapperspb.BoolValue:
		return strconv.FormatBool(v.GetValue()), true
	case *wrapperspb.Int64Value:
		return strconv.FormatInt(v.GetValue(), 10), true
	case *wrapperspb.Int32Value:
		return strconv.FormatInt(int64(v.GetValue()), 10), true
	case *wrapperspb.UInt64Value:
		return strconv.FormatUint(v.GetValue(), 10), true
	case *wrapperspb.UInt32Value:
		return strconv.FormatUint(uint64(v.GetValue()), 10), true
	case *wrapperspb.DoubleValue:
		return strconv.FormatFloat(v.GetValue(), 'g', -1, 64), true
	case *wrapperspb.FloatValue:
		return strconv.FormatFloat(float64(v.GetValue()), 'g', -1, 32), true
	case *structpb.ListValue:
		return printList(v)
	}
	return "", false
}

// printList joins the list's items with ", "; a list holding anything but
// strings, numbers and bools cannot be printed.
func printList(l *structpb.ListValue) (string, bool) {
	items := make([]string, 0, len(l.GetValues()))
	for _, v := range l.GetValues() {
		switch k := v.GetKind().(type) {
		case *structpb.Value_StringValue:
			items = append(items, k.StringValue)
		case *structpb.Value_NumberValue:
			items = append(items, strconv.FormatFloat(k.NumberValue, 'g', -1, 64))
		case *structpb.Value_BoolValue:
			items = append(items, strconv.FormatBool(k.BoolValue))
		default:
			return "", false
		}
	}
	return strings.Join(items, ", "), true
}
