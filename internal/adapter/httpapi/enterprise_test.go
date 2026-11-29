package httpapi_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
)

type memEnterpriseStore struct {
	dfir      []forensics.HostSweepReport
	watchlist []forensics.WatchlistItem
	fleet     []forensics.FleetNodeForensics
	nextID    int64
}

func (m *memEnterpriseStore) VerifyAuditChain(context.Context) (audit.ChainReport, error) {
	return audit.ChainReport{Valid: true, TotalRows: 5, ChainedRows: 5, HeadHash: "abcdef0123456789", Reason: "valid"}, nil
}
func (m *memEnterpriseStore) SaveDFIRSnapshot(_ context.Context, rep forensics.HostSweepReport) (forensics.SnapshotMeta, error) {
	m.dfir = append(m.dfir, rep)
	return forensics.SnapshotMeta{ID: int64(len(m.dfir)), CapturedAt: rep.CapturedAt, Hostname: rep.Hostname, RiskScore: rep.RiskScore}, nil
}
func (m *memEnterpriseStore) ListDFIRSnapshots(context.Context, int) ([]forensics.SnapshotMeta, error) {
	out := make([]forensics.SnapshotMeta, 0, len(m.dfir))
	for i, r := range m.dfir {
		out = append(out, forensics.SnapshotMeta{ID: int64(i + 1), CapturedAt: r.CapturedAt, Hostname: r.Hostname, RiskScore: r.RiskScore})
	}
	return out, nil
}
func (m *memEnterpriseStore) LoadDFIRSnapshot(_ context.Context, id int64) (forensics.HostSweepReport, bool, error) {
	if id < 1 || int(id) > len(m.dfir) {
		return forensics.HostSweepReport{}, false, nil
	}
	return m.dfir[id-1], true, nil
}
func (m *memEnterpriseStore) LatestDFIRSnapshot(context.Context) (*forensics.HostSweepReport, error) {
	if len(m.dfir) == 0 {
		return nil, nil
	}
	r := m.dfir[len(m.dfir)-1]
	return &r, nil
}
func (m *memEnterpriseStore) SaveHardeningSnapshot(_ context.Context, at time.Time, host string, rep hardening.Report) (forensics.HardeningSnapshotMeta, error) {
	return forensics.HardeningSnapshotMeta{ID: 1, CapturedAt: at, Hostname: host, ScorePercent: rep.Score}, nil
}
func (m *memEnterpriseStore) ListHardeningSnapshots(context.Context, int) ([]forensics.HardeningSnapshotMeta, error) {
	return []forensics.HardeningSnapshotMeta{}, nil
}
func (m *memEnterpriseStore) ListWatchlist(context.Context) ([]forensics.WatchlistItem, error) {
	return m.watchlist, nil
}
func (m *memEnterpriseStore) UpsertWatchlist(_ context.Context, items []forensics.WatchlistItem) ([]forensics.WatchlistItem, error) {
	for i := range items {
		m.nextID++
		items[i].ID = m.nextID
		m.watchlist = append(m.watchlist, items[i])
	}
	return items, nil
}
func (m *memEnterpriseStore) DeleteWatchlistItem(_ context.Context, id int64) (bool, error) {
	for i, it := range m.watchlist {
		if it.ID == id {
			m.watchlist = append(m.watchlist[:i], m.watchlist[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}
func (m *memEnterpriseStore) ListFleetForensics(context.Context) ([]forensics.FleetNodeForensics, error) {
	return m.fleet, nil
}

func TestEnterpriseEndpointsBundleWatchlistDiffAndMetrics(t *testing.T) {
	store := &memEnterpriseStore{
		fleet: []forensics.FleetNodeForensics{{
			NodeID: "node-1", Hostname: "node-1", DFIRRiskScore: 40, HardeningScore: 85,
			Sweep: forensics.BuildSweepReport(time.Now().UTC(), forensics.RawHostSweep{
				Hostname: "node-1", Live: true,
				Persistence: []forensics.PersistenceArtifact{{Category: "ld-preload", Path: "/etc/ld.so.preload", Detail: "/tmp/x.so"}},
			}, 2),
		}},
	}
	seed := bytes.Repeat([]byte{0x11}, ed25519.SeedSize)
	h := httpapi.New(httpapi.Deps{
		Token:         "tok-secret",
		Enterprise:    store,
		SigningSeed:   seed,
		ExposeMetrics: true,
		Posture:       func() hardening.Report { return hardening.Report{Score: 82, Hardened: 10, Exposed: 2} },
		FIM: func(map[string]string) forensics.FIMReport {
			return forensics.FIMReport{Hostname: "lab", Live: true, TotalChecked: 2}
		},
	})

	req := func(method, path, body string, withTok bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:7070"+path, strings.NewReader(body))
		r.Host = "127.0.0.1:7070"
		if withTok {
			r.Header.Set("Origin", "http://127.0.0.1:7070")
			r.Header.Set(httpapi.TokenHeader, "tok-secret")
		}
		if body != "" || method != http.MethodGet {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	// 1. Audit verify
	if w := req(http.MethodGet, "/api/v1/audit/verify", "", false); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"valid":true`) {
		t.Fatalf("audit verify = %d %s", w.Code, w.Body.String())
	}

	// 2. Signed evidence bundle .tar.gz
	wBundle := req(http.MethodGet, "/api/v1/forensics/bundle", "", false)
	if wBundle.Code != http.StatusOK || wBundle.Header().Get("X-Ometsuke-Bundle-Signed") != "true" {
		t.Fatalf("bundle = %d signed=%q", wBundle.Code, wBundle.Header().Get("X-Ometsuke-Bundle-Signed"))
	}
	if _, err := gzip.NewReader(bytes.NewReader(wBundle.Body.Bytes())); err != nil {
		t.Fatalf("bundle not valid gzip: %v", err)
	}

	// 3. Snapshot + history + diff (POST requires mutation token)
	if w := req(http.MethodPost, "/api/v1/forensics/snapshot", `{}`, false); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without token on snapshot, got %d", w.Code)
	}
	if w := req(http.MethodPost, "/api/v1/forensics/snapshot", `{}`, true); w.Code != http.StatusCreated {
		t.Fatalf("snapshot = %d %s", w.Code, w.Body.String())
	}
	if w := req(http.MethodGet, "/api/v1/forensics/diff", "", false); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"has_baseline":true`) {
		t.Fatalf("diff = %d %s", w.Code, w.Body.String())
	}

	// 4. Watchlist add/list/delete
	wAdd := req(http.MethodPost, "/api/v1/forensics/watchlist", `{"kind":"ip","value":"198.51.100.7","label":"C2"}`, true)
	if wAdd.Code != http.StatusCreated {
		t.Fatalf("watchlist add = %d %s", wAdd.Code, wAdd.Body.String())
	}
	if w := req(http.MethodDelete, "/api/v1/forensics/watchlist/1", "", true); w.Code != http.StatusOK {
		t.Fatalf("watchlist delete = %d %s", w.Code, w.Body.String())
	}

	// 5. Fleet-wide IOC hunt + FIM + DNS + Prometheus /metrics
	wHunt := req(http.MethodGet, "/api/v1/nodes/ioc-hunt?patterns=ld.so.preload", "", false)
	var huntRes struct {
		NodesScanned int `json:"nodes_scanned"`
		TotalMatches int `json:"total_matches"`
	}
	if wHunt.Code != http.StatusOK || json.Unmarshal(wHunt.Body.Bytes(), &huntRes) != nil || huntRes.NodesScanned != 1 || huntRes.TotalMatches < 1 {
		t.Fatalf("fleet ioc hunt = %d %s", wHunt.Code, wHunt.Body.String())
	}
	if w := req(http.MethodGet, "/api/v1/forensics/fim", "", false); w.Code != http.StatusOK {
		t.Fatalf("fim = %d", w.Code)
	}
	if w := req(http.MethodGet, "/api/v1/forensics/dns", "", false); w.Code != http.StatusOK {
		t.Fatalf("dns = %d", w.Code)
	}
	wMet := req(http.MethodGet, "/metrics", "", false)
	if wMet.Code != http.StatusOK || !strings.Contains(wMet.Body.String(), "ometsuke_audit_chain_valid 1") || !strings.Contains(wMet.Body.String(), "ometsuke_hardening_score_percent 82") {
		t.Fatalf("metrics = %d %s", wMet.Code, wMet.Body.String())
	}
}
