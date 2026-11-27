package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/egresscontrol"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestFirewallSourceWithoutHostAdapter(t *testing.T) {
	service := egresscontrol.New(nil, nil, porttest.NewStore(), "operator")
	for _, tc := range []struct {
		mode apitypes.EgressDataSource
		want string
	}{
		{apitypes.EgressDataSourceLive, "stored"},
		{apitypes.EgressDataSourceDemo, "demo"},
		{apitypes.EgressDataSourceReplay, "replay"},
	} {
		h := httpapi.New(httpapi.Deps{Egress: service, EgressSource: tc.mode, Token: testToken})
		res, body := do(t, h, http.MethodGet, "/api/v1/egress", "")
		var view apitypes.EgressView
		if err := json.Unmarshal(body, &view); err != nil || res.StatusCode != http.StatusOK || !view.ReadOnly || view.DataSource == nil || string(*view.DataSource) != tc.want {
			t.Errorf("run mode %s: got HTTP %d %s, want read-only %s", tc.mode, res.StatusCode, body, tc.want)
		}
	}
}
