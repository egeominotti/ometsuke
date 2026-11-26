package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/settings"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func TestGetSettingsMapsTheCurrentConfiguration(t *testing.T) {
	s := settings.New(settings.Facts{Listen: "127.0.0.1:7070", MCP: true, WhenBudgetOut: "record"}, nil, func(context.Context) (budget.Day, error) {
		return budget.Day{Cap: 1_000_000, Spent: 120_000}, nil
	}, nil)
	h := httpapi.New(httpapi.Deps{Settings: s, Log: discardLog()})
	code, body := getBody(t, h, "/api/v1/settings")
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	var v apitypes.Settings
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Links) != 6 || v.Links[5].State != "on" || v.LinksNote == "" || v.Judgment.BudgetPercent != 12 || len(v.Judgment.WhenOut) != 2 || len(v.Access.Rows) != 8 ||
		v.Judgment.WhenOut[0].Selected || !v.Judgment.WhenOut[1].Selected || !v.Access.Redact.Checked ||
		v.Access.Rows[0].Mono == nil || !*v.Access.Rows[0].Mono || v.Access.Rows[1].Mono != nil {
		t.Fatalf("Settings response = %+v", v)
	}
}

func TestGetSettingsWithNoFactsStillReturns200(t *testing.T) {
	code, body := getBody(t, httpapi.New(httpapi.Deps{Log: discardLog()}), "/api/v1/settings")
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	var v apitypes.Settings
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	if v.Links == nil || v.Access.Rows == nil || v.Judgment.WhenOut == nil {
		t.Fatalf("empty arrays = %+v", v)
	}
}
