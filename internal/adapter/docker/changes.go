package docker

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const (
	changesTTL        = 15 * time.Second
	maxChangesEntries = 256
	maxChangesCache   = 256
)

type cachedChanges struct {
	paths []string
	known bool
	until time.Time
}

var _ port.ContainerChanges = (*Directory)(nil)

// AddedFiles queries read-only GET /containers/{id}/changes to report files
// added (Kind=1) or modified (Kind=0) in the container's writable overlay layer
// relative to its base OCI image. It caches results briefly and degrades
// gracefully to known=false when Docker is unavailable or the container is gone.
func (d *Directory) AddedFiles(ctx context.Context, id ledger.ContainerID) ([]string, bool, error) {
	if !isHexID(id) {
		return nil, false, nil
	}
	now := d.now()
	d.mu.Lock()
	if d.down.err != nil && now.Before(d.down.until) {
		d.mu.Unlock()
		return nil, false, nil
	}
	if hit, ok := d.changes[id]; ok && now.Before(hit.until) {
		d.mu.Unlock()
		return slices.Clone(hit.paths), hit.known, nil
	}
	d.mu.Unlock()

	paths, known := d.fetchChanges(ctx, id)
	if ctx.Err() != nil {
		return nil, false, nil
	}

	d.mu.Lock()
	if d.changes == nil || len(d.changes) >= maxChangesCache {
		d.changes = make(map[ledger.ContainerID]cachedChanges, 16)
	}
	d.changes[id] = cachedChanges{paths: slices.Clone(paths), known: known, until: d.now().Add(changesTTL)}
	d.mu.Unlock()
	return paths, known, nil
}

func (d *Directory) fetchChanges(ctx context.Context, id ledger.ContainerID) ([]string, bool) {
	reqCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "http://docker/containers/"+string(id)+"/changes", nil)
	if err != nil {
		return nil, false
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer+1))
	if err != nil || len(body) > maxAnswer {
		return nil, false
	}
	var raw []struct {
		Path string `json:"Path"`
		Kind int    `json:"Kind"` // 0 = Modified, 1 = Added, 2 = Deleted
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, false
	}
	seen := make(map[string]struct{}, min(len(raw), maxChangesEntries))
	paths := make([]string, 0, min(len(raw), maxChangesEntries))
	for _, item := range raw {
		if (item.Kind != 0 && item.Kind != 1) || item.Path == "" {
			continue
		}
		if _, dup := seen[item.Path]; dup {
			continue
		}
		seen[item.Path] = struct{}{}
		paths = append(paths, item.Path)
		if len(paths) >= maxChangesEntries {
			break
		}
	}
	slices.Sort(paths)
	return paths, true
}
