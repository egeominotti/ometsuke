package e2e

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

const policyBase = "/api/v1/policies"
const markerName = "ometsuke-lab-enforce"

func policyFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "testdata", "policies", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func (p *proc) policyPost(path string, body map[string]string, want int) []byte {
	p.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		p.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, p.base+policyBase+path, bytes.NewReader(data))
	if err != nil {
		p.t.Fatal(err)
	}
	req.Header.Set("Origin", p.base)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Ometsuke-Token", p.token())
	res, err := client.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		p.t.Fatal(err)
	}
	if res.StatusCode != want {
		p.t.Fatalf("POST %s = %d %s, want %d", path, res.StatusCode, raw, want)
	}
	return raw
}
func policyBinary(t *testing.T) (*proc, *tetragontest.Server, string) {
	t.Helper()
	dir := t.TempDir()
	text := policyFixture(t, markerName)
	if err := os.WriteFile(filepath.Join(dir, markerName+".yaml"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	fake := tetragontest.Start(t, tetragontest.Options{PolicySchema: policyschema.New()})
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", t.TempDir(), "-policies", dir, "-operator", "Ada", "-tetragon", fake.Addr())
	p.base = "http://" + addr
	p.waitReady()
	p.waitAgent("connected")
	return p, fake, text
}
func (p *proc) newestPolicyAction(want string) {
	p.t.Helper()
	var log struct{ Rows []wireAuditRow }
	p.getJSON("/api/v1/audit", &log)
	if len(log.Rows) == 0 || log.Rows[0].What != want {
		p.t.Fatalf("newest audit row = %+v, want %s", log.Rows, want)
	}
}

func TestPolicyLifecycle(t *testing.T) {
	p, fake, text := policyBinary(t)
	var list apitypes.Policies
	p.getJSON(policyBase, &list)
	if len(list.Rows) != 1 || list.Rows[0].Standing != "unproven" || list.Rows[0].Next.Label != "Load it in watch mode" {
		t.Fatalf("initial policies = %+v", list.Rows)
	}
	var validation apitypes.PolicyValidation
	body := p.policyPost("/validate", map[string]string{"text": policyFixture(t, "bad-operator")}, 200)
	if err := json.Unmarshal(body, &validation); err != nil || len(validation.Problems) != 1 || validation.SealedAs != "Ada" {
		t.Fatalf("validation = %+v, %v", validation, err)
	}
	load := p.policyPost("/load", map[string]string{"text": text, "reason": "Observe the synthetic marker"}, 200)
	var loaded apitypes.PolicyName
	if err := json.Unmarshal(load, &loaded); err != nil || loaded.Name != markerName {
		t.Fatalf("load = %s, %v", load, err)
	}
	p.newestPolicyAction("Loaded a policy in watch mode")
	var preview apitypes.PolicyEnforcePreview
	p.getJSON(policyBase+"/"+markerName+"/enforce", &preview)
	if !preview.CanEnforce || preview.CanWatch || preview.Warning == nil || !strings.Contains(preview.Warning.Title, "has not matched") {
		t.Fatalf("preview = %+v", preview)
	}
	fake.SetCounters(markerName, policy.Counters{Post: 3, MonitorSignal: 3})
	p.getJSON(policyBase, &list)
	if list.Rows[0].Did != "Would have killed 3" {
		t.Fatal(list.Rows[0].Did)
	}
	action := map[string]string{"reason": "Approved for the fake agent", "confirm": "wrong"}
	p.policyPost("/"+markerName+"/enforce", action, 400)
	action["confirm"] = markerName
	p.policyPost("/"+markerName+"/enforce", action, 204)
	p.newestPolicyAction("Switched a policy to enforce")
	p.getJSON(policyBase+"/"+markerName+"/enforce", &preview)
	if preview.CanEnforce || !preview.CanWatch {
		t.Fatalf("after enforcing: %+v", preview)
	}
	var status apitypes.Status
	p.getJSON("/api/v1/status", &status)
	if status.Enforcing == nil || *status.Enforcing != "1 of 1 policies" {
		t.Fatalf("status = %+v", status.Enforcing)
	}
	p.policyPost("/"+markerName+"/watch", action, 204)
	p.newestPolicyAction("Returned a policy to watching")
	p.getJSON(policyBase, &list)
	if list.Rows[0].Standing != "watching" {
		t.Fatal(list.Rows[0].Standing)
	}
}
func TestRefusedSwitch(t *testing.T) {
	p, fake, text := policyBinary(t)
	p.policyPost("/load", map[string]string{"text": text, "reason": "review"}, 200)
	fake.FailNext("ConfigureTracingPolicy", errors.New("maintenance"))
	p.policyPost("/"+markerName+"/enforce", map[string]string{"confirm": markerName, "reason": "test the refusal"}, 502)
	p.newestPolicyAction("Tetragon refused the switch to enforce")
	var v apitypes.PolicyView
	p.getJSON(policyBase+"/"+markerName, &v)
	if v.Standing != "watching" {
		t.Fatal(v.Standing)
	}
}
func TestPoliciesWhileReplaying(t *testing.T) {
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", t.TempDir(), "-replay", "../testdata/recordings/lab-docker-exec.jsonl")
	p.base = "http://" + addr
	p.waitReady()
	resp, body := p.fetch("GET", policyBase, "")
	if resp.StatusCode != 503 || !strings.Contains(body, "not_configured") || !strings.Contains(body, "This instance replays a recording") {
		t.Fatalf("replay = %d %s", resp.StatusCode, body)
	}
	p.policyPost("/validate", map[string]string{"text": policyFixture(t, markerName)}, 200)
}
