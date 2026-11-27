package workload

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func runLocal(ctx context.Context, program string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	// The manager must be the local system manager even when the invoking
	// account uses a custom bus address or remote systemd settings.
	cmd.Env = []string{"LANG=C", "PATH=/usr/sbin:/usr/bin:/sbin:/bin"}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	const limit = 2 << 20
	body, readErr := io.ReadAll(io.LimitReader(out, limit+1))
	if len(body) > limit || readErr != nil {
		cancel()
	}
	waitErr := cmd.Wait()
	if readErr != nil {
		return nil, readErr
	}
	if len(body) > limit {
		return nil, errs.Unavailable("System manager response is too large", "Inspect a smaller workload inventory.")
	}
	return body, waitErr
}

func (d *Directory) service(ctx context.Context, key string) (identity, error) {
	id := strings.TrimPrefix(key, "systemd:")
	out, err := runLocal(ctx, "/usr/bin/systemctl", "--system", "show", "--property=Id,LoadState,ActiveState,SubState,InvocationID,MainPID,ControlGroup", "--", id)
	props := map[string]string{}
	for line := range strings.SplitSeq(string(out), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			props[k] = v
		}
	}
	if props["LoadState"] == "not-found" || (props["Id"] == id && (props["ActiveState"] == "inactive" || props["ActiveState"] == "failed")) {
		return identity{}, errs.ErrNotFound
	}
	if err != nil {
		return identity{}, errs.Unavailable("System service lookup failed", "Verify that the local system manager is available.")
	}
	pid, err := strconv.Atoi(props["MainPID"])
	if err != nil || pid <= 1 || props["Id"] != id || props["ActiveState"] != "active" || props["SubState"] != "running" || len(props["InvocationID"]) != 32 || props["ControlGroup"] == "" {
		return identity{}, errs.Conflict("Service has no stable running invocation", "Select a running service with its own main process and cgroup.")
	}
	v := identity{key: key, name: id, pid: pid, invocation: props["InvocationID"], membership: props["ControlGroup"]}
	guard, err := d.serviceConditions(ctx, id)
	v.eligible = err == nil && hasGuard(guard, d.executable, d.owner, key)
	if !v.eligible {
		v.limitation = "Observation only. To enable enforcement, install the generation guard as the service's first ExecCondition."
	}
	return v, nil
}

func (d *Directory) serviceConditions(ctx context.Context, id string) ([]condition, error) {
	body, err := runLocal(ctx, "/usr/bin/busctl", "--system", "--json=short", "get-property", "org.freedesktop.systemd1", unitObjectPath(id), "org.freedesktop.systemd1.Service", "ExecConditionEx")
	if err != nil {
		return nil, err
	}
	var table struct {
		Type string
		Data [][]json.RawMessage
	}
	if err := json.Unmarshal(body, &table); err != nil {
		return nil, err
	}
	if table.Type != "a(sasasttttuii)" || len(table.Data) == 0 || len(table.Data[0]) < 3 {
		return nil, nil
	}
	row := table.Data[0]
	var c condition
	for i, field := range []any{&c.Path, &c.Arguments, &c.Flags} {
		if err := json.Unmarshal(row[i], field); err != nil {
			return nil, err
		}
	}
	return []condition{c}, nil
}

func unitObjectPath(unit string) string {
	var out strings.Builder
	out.WriteString("/org/freedesktop/systemd1/unit/")
	for i, r := range []byte(unit) {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9') {
			out.WriteByte(r)
		} else {
			fmt.Fprintf(&out, "_%02x", r)
		}
	}
	return out.String()
}

func serviceCandidates(ctx context.Context) ([]candidate, error) {
	body, err := runLocal(ctx, "/usr/bin/systemctl", "--system", "list-units", "--type=service", "--state=running", "--output=json", "--no-pager")
	if err != nil {
		return nil, errs.Unavailable("System service discovery unavailable", "Check access to the local system manager.")
	}
	var units []struct{ Unit string }
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&units); err != nil {
		return nil, err
	}
	if len(units) > 256 {
		return nil, errs.Unavailable("System service inventory exceeds 256 running workloads", "Select the systemd unit directly.")
	}
	var out []candidate
	for _, v := range units {
		if ValidKey("systemd:" + v.Unit) {
			out = append(out, candidate{"systemd:" + v.Unit, v.Unit, "systemd"})
		}
	}
	return out, nil
}
