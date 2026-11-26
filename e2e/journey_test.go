package e2e

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type journeyGateway struct{ Socket, Metrics string }

func startJourneyGateway(t *testing.T) journeyGateway {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "faketetragon")
	build := exec.Command("go", "build", "-o", bin, "./internal/adapter/tetragon/tetragontest/faketetragon")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the wire fake: %v, %s", err, output)
	}
	short, err := os.MkdirTemp("", "om-journey-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(short) })
	cmd := exec.CommandContext(t.Context(), bin, "-socket", filepath.Join(short, "t.sock"), "-recording", filepath.Join(root, "testdata/recordings/lab-docker-exec.jsonl"), "-metrics", filepath.Join(root, "internal/adapter/metrics/testdata/metrics-v1.8.0.txt"))
	cmd.Dir = root
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); cmd.Wait() })
	var fake journeyGateway
	if err := json.NewDecoder(out).Decode(&fake); err != nil || !strings.HasPrefix(fake.Socket, "unix://"+short+"/") || !strings.HasPrefix(fake.Metrics, "http://127.0.0.1:") {
		t.Fatalf("fake endpoints: %v", err)
	}
	return fake
}

func TestEverySection(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	modelStub(t, localDraft)
	t.Setenv("LIQUID_API_KEY", "local-liquid-unused")
	t.Setenv("LIQUID_BASE_URL", "http://127.0.0.1:1")
	dir := t.TempDir()
	fake := startJourneyGateway(t)
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", dir, "-mcp", "-tetragon-metrics", fake.Metrics)
	p.base = "http://" + addr
	p.waitReady()
	if p.agent().State != "none" {
		t.Fatal("first run already has a source")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base+"/api/v1/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	if status, _, _ := p.connect(fake.Socket); status != 204 {
		t.Fatalf("first-run connect: %d", status)
	}
	scanner := bufio.NewScanner(stream.Body)
	read := false
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "data: ") {
			var e wireEntry
			if json.Unmarshal([]byte(strings.TrimPrefix(scanner.Text(), "data: ")), &e) == nil && e.ID != "" {
				read = true
				break
			}
		}
	}
	if !read {
		t.Fatalf("no live entry delivered after connecting: %v", scanner.Err())
	}
	stream.Body.Close()
	p.count(53)
	p.waitAgent("connected")
	h := p.health()
	if len(h.Stages) != 5 || h.Agent.Socket != fake.Socket || h.Kernel.Line == "" {
		t.Errorf("health missing a stage, probe report or source")
	}
	s := p.instruments()
	if s.Tetragon == nil || !strings.Contains(s.Tetragon.Text, "connected") {
		t.Error("top bar did not observe connection")
	}
	row := p.waitingDecision()
	var c casePage
	casePath := "/api/v1/decisions/" + row.ID
	p.getJSON(casePath, &c)
	if row.Confidence != .94 || !strings.HasPrefix(row.Action, "Isolate ") || c.Seal.Reason == "" {
		t.Fatal("the live recording produced no reviewed draft")
	}
	p.policyPost("/load", map[string]string{"text": policyFixture(t, markerName), "reason": "Observe the in-memory fixture."}, 200)
	var policies struct {
		Rows []struct{ Name, Standing string }
	}
	p.getJSON(policyBase, &policies)
	if len(policies.Rows) != 1 || policies.Rows[0].Standing != "watching" {
		t.Fatal("the fake policy did not start in watch mode")
	}
	p.policyPost("/"+markerName+"/enforce", map[string]string{"confirm": markerName, "reason": "Approve the in-memory transition."}, 204)
	var status struct{ Enforcing string }
	p.getJSON("/api/v1/status", &status)
	if status.Enforcing != "1 of 1 policies" {
		t.Errorf("policy status %q", status.Enforcing)
	}
	if p.casePost(casePath+"/seal", map[string]string{"verdict": "approved", "reason": c.Seal.Reason}, nil) != 204 {
		t.Fatal("human case seal refused")
	}
	var audit struct{ Rows []wireAuditRow }
	p.getJSON("/api/v1/audit", &audit)
	if len(audit.Rows) != 5 {
		t.Fatalf("audit rows %d", len(audit.Rows))
	}
	want := []string{"Approved: " + row.Action, "Switched a policy to enforce", "Loaded a policy in watch mode", "Opened case 0001", "Connected to Tetragon"}
	for i, r := range audit.Rows {
		if r.What != want[i] {
			t.Errorf("audit row %d %q", i, r.What)
		}
	}
	_, body := p.fetch(http.MethodGet, "/api/v1/audit/export", "")
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if len(lines) != len(audit.Rows) {
		t.Fatal("incomplete export")
	}
	for i, line := range lines {
		var r wireAuditRecord
		if json.Unmarshal([]byte(line), &r) != nil || r.ID != audit.Rows[len(audit.Rows)-1-i].ID {
			t.Errorf("export row %d", i)
		}
	}
	var settings struct {
		Links []struct{ Name, Address string }
	}
	p.getJSON("/api/v1/settings", &settings)
	if !slices.ContainsFunc(settings.Links, func(l struct{ Name, Address string }) bool { return strings.Contains(l.Address, "TYPESAFE_API_KEY") }) {
		t.Error("settings did not identify the judge key source")
	}
	mc := mcpHTTP(t, p.base)
	checkMCPTools(t, mc)
	var viaMCP struct{ Rows []wireAuditRow }
	mcpRead(t, mc, "audit_read", map[string]int{"limit": 5}, &viaMCP)
	if !slices.Equal(viaMCP.Rows, audit.Rows) {
		t.Errorf("MCP audit differs from HTTP")
	}
	assertNoServiceKeys(t, p, casePath)
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	next := startWithout(t, dir)
	next.waitAgent("connected")
	next.count(53)
	next.getJSON(casePath, &c)
	if c.Status != "sealed" {
		t.Error("the operator seal disappeared after restarting")
	}
	next.getJSON("/api/v1/audit", &viaMCP)
	if len(viaMCP.Rows) < 5 || viaMCP.Rows[len(viaMCP.Rows)-5].ID != audit.Rows[0].ID {
		t.Error("audit history changed after restarting")
	}
}
