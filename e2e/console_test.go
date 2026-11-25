package e2e

import (
	"net/http"
	"testing"
	"time"
)

type wireDensity struct {
	From          string `json:"from"`
	Until         string `json:"until"`
	BucketSeconds int    `json:"bucket_seconds"`
	Total         int    `json:"total"`
	Buckets       []struct {
		Low      int `json:"low"`
		Medium   int `json:"medium"`
		High     int `json:"high"`
		Critical int `json:"critical"`
	} `json:"buckets"`
}

func TestBinaryListsContainers(t *testing.T) {
	p := start(t, "")
	p.entries(11, 5*time.Second)

	var list struct {
		Containers []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Image string `json:"image"`
		} `json:"containers"`
	}
	p.getJSON("/api/v1/containers", &list)
	if len(list.Containers) != 1 {
		t.Fatalf("containers = %+v, want exactly one", list.Containers)
	}
	c := list.Containers[0]
	if c.ID != containerID || c.Name != "checkout-api" || c.Image != "registry.example/checkout-api:2.4.1" {
		t.Errorf("container = %+v", c)
	}
}

func TestBinaryCountsDensity(t *testing.T) {
	p := start(t, "")
	p.entries(11, 5*time.Second)

	var d wireDensity
	p.getJSON("/api/v1/density", &d)
	if d.Total != 11 || len(d.Buckets) != 30 || d.BucketSeconds != 30 {
		t.Fatalf("total %d, %d buckets of %d seconds, want 11 and 30 of 30", d.Total, len(d.Buckets), d.BucketSeconds)
	}
	if d.From != "2026-11-25T13:47:30Z" || d.Until != "2026-11-25T14:02:30Z" {
		t.Errorf("window = %s to %s", d.From, d.Until)
	}
	type counts struct{ low, medium, high, critical int }
	want := map[int]counts{29: {low: 7, critical: 1}, 21: {low: 1}, 23: {low: 1}, 26: {low: 1}}
	for i, b := range d.Buckets {
		if got := (counts{b.Low, b.Medium, b.High, b.Critical}); got != want[i] {
			t.Errorf("bucket %d = %+v, want %+v", i, got, want[i])
		}
	}

	resp, err := client.Get(p.base + "/api/v1/density?window_seconds=10")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("window_seconds=10 status = %d, want 400", resp.StatusCode)
	}
}
