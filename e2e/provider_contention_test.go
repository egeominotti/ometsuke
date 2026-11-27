package e2e

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestProviderConfigurationRemainsReadableDuringASave(t *testing.T) {
	localDecisionEnv(t)
	data := t.TempDir()
	p := startSettingsIn(t, data, nil, "-replay", fixture(t))
	var edit map[string]any
	p.getJSON(providerPath, &edit)
	revision := edit["revision"]
	edit["budget_usd"] = "8.00"
	for _, name := range []string{"jev", "liquid", "llm"} {
		delete(edit[name].(map[string]any), "has_key")
	}
	body, err := json.Marshal(edit)
	if err != nil {
		t.Fatal(err)
	}
	put, err := http.NewRequestWithContext(t.Context(), http.MethodPut, p.base+providerPath, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	put.Header.Set("Origin", p.base)
	put.Header.Set("Content-Type", "application/json")
	put.Header.Set("Ometsuke-Token", p.token())

	// Hold the test database's writer slot to pause the audit commit.
	db, err := sql.Open("sqlite", filepath.Join(data, "ometsuke.db")+"?_txlock=immediate&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	saved := make(chan error, 1)
	go func() {
		resp, err := client.Do(put)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				err = fmt.Errorf("save returned %s", resp.Status)
			}
		}
		saved <- err
	}()
	labWait(t, "the staged provider edit", 3*time.Second, func() bool {
		_, err := os.Stat(filepath.Join(data, "providers.json.pending"))
		return err == nil
	})

	read, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	get, err := http.NewRequestWithContext(read, http.MethodGet, p.base+providerPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(get)
	if err != nil {
		t.Fatalf("read blocked behind the pending save: %v", err)
	}
	defer resp.Body.Close()
	var view map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&view); err != nil || view["revision"] != revision || view["budget_usd"] != "3.00" {
		t.Fatalf("read did not return the previous applied revision: %v, %v", view, err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := <-saved; err != nil {
		t.Fatal(err)
	}
	p.getJSON(providerPath, &view)
	if view["budget_usd"] != "8.00" || view["revision"] == revision {
		t.Fatal("successful save failed to publish its new revision")
	}
}
