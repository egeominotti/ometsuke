package apitypes_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestFromConnection(t *testing.T) {
	since := time.Date(2026, 11, 25, 13, 0, 0, 0, time.FixedZone("CET", 3600))
	got := apitypes.FromConnection(health.Connection{
		State: health.ConnReconnecting, Socket: "unix:///run/t.sock", Since: since, Problem: "no socket", Filter: "true",
	})
	if got.State != apitypes.AgentStateReconnecting || got.Socket != "unix:///run/t.sock" || got.Filter != "true" ||
		got.Since == nil || !got.Since.Equal(since) || got.Since.Location() != time.UTC || got.Problem == nil || *got.Problem != "no socket" {
		t.Errorf("FromConnection = %+v", got)
	}
	none := apitypes.FromConnection(health.Connection{State: health.ConnNone})
	if none.Since != nil || none.Problem != nil || none.State != apitypes.AgentStateNone {
		t.Errorf("FromConnection(none) = %+v, want no since and no problem", none)
	}
}

func TestEveryConnectionStateHasAWireValue(t *testing.T) {
	states := []health.ConnState{health.ConnNone, health.ConnConnecting, health.ConnConnected, health.ConnReconnecting, health.ConnReplay}
	wire := generated(t, "AgentState")
	if len(wire) != len(states) {
		t.Errorf("the contract has %d agent states, the domain %d", len(wire), len(states))
	}
	for _, s := range states {
		if got := apitypes.FromConnection(health.Connection{State: s}).State; !got.Valid() {
			t.Errorf("domain state %q is not a contract value", s)
		}
	}
}
