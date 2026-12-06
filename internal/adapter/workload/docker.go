package workload

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func (d *Directory) dockerJSON(ctx context.Context, path string, out any) error {
	if d.client == nil {
		return errs.NotConfigured("Docker discovery disabled", "Configure the local Docker Engine socket for container workloads.")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker"+path, nil)
	if err != nil {
		return err
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return errs.Unavailable("Docker discovery unavailable", "Check access to the local Docker socket.")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return errs.ErrNotFound
	}
	if resp.StatusCode != 200 {
		return errs.Unavailable("Docker inspection failed", "Check the local Docker Engine state.")
	}
	const limit = 4 << 20
	buf, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if len(buf) > limit {
		return errs.Unavailable("Docker response exceeded its limit", "Inspect a smaller local workload inventory.")
	}
	return json.Unmarshal(buf, out)
}

func (d *Directory) container(ctx context.Context, key string) (identity, error) {
	id := strings.TrimPrefix(key, "docker:")
	var info struct {
		ID, Name string
		State    struct {
			Pid                 int
			Running, Restarting bool
			StartedAt           string
		}
		HostConfig struct {
			Privileged bool
			CapAdd     []string
		}
	}
	if err := d.dockerJSON(ctx, "/containers/"+id+"/json", &info); err != nil {
		return identity{}, err
	}
	if info.ID == id && !info.State.Running && !info.State.Restarting {
		return identity{}, errs.ErrNotFound
	}
	if info.ID != id || !info.State.Running || info.State.Restarting || info.State.Pid <= 1 || info.State.StartedAt == "" {
		return identity{}, errs.Conflict("Container generation is unavailable", "Select the full ID of a running container.")
	}
	v := identity{key: key, name: strings.TrimPrefix(info.Name, "/"), pid: info.State.Pid, invocation: info.State.StartedAt, eligible: true}
	for _, cap := range info.HostConfig.CapAdd {
		switch strings.TrimPrefix(strings.ToUpper(cap), "CAP_") {
		case "ALL", "BPF", "SYS_ADMIN":
			v.eligible = false
		}
	}
	if info.HostConfig.Privileged || !v.eligible {
		v.eligible = false
		v.limitation = "Privileged workloads can change host controls. Observation only."
	}
	return v, nil
}

func (d *Directory) dockerCandidates(ctx context.Context) ([]candidate, error) {
	var entries []struct {
		ID    string
		Names []string
	}
	if err := d.dockerJSON(ctx, "/containers/json?limit=257&filters=%7B%22status%22%3A%5B%22running%22%5D%7D", &entries); err != nil {
		return nil, err
	}
	if len(entries) > 256 {
		return nil, errs.Unavailable("Docker inventory exceeds 256 running workloads", "Select a workload directly by its full ID.")
	}
	var result []candidate
	for _, entry := range entries {
		if !fullDocker.MatchString(entry.ID) {
			continue
		}
		name := entry.ID
		if len(entry.Names) > 0 {
			name = strings.TrimPrefix(entry.Names[0], "/")
		}
		result = append(result, candidate{"docker:" + entry.ID, name, "docker"})
	}
	return result, nil
}
