// Package workload discovers the live Linux identities used for outbound TCP controls.
package workload

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/dockerhttp"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const cgroupRoot = "/sys/fs/cgroup"

var fullDocker = regexp.MustCompile(`^[0-9a-f]{64}$`)
var unitName = regexp.MustCompile(`^[a-zA-Z0-9_:.@\\-]+\.service$`)

// Directory uses a fresh runtime inspection for each selected workload.
type Directory struct {
	client            *http.Client
	owner, executable string
}

func New(socket, owner, executable string) *Directory {
	d := &Directory{owner: owner, executable: executable}
	if strings.HasPrefix(socket, "unix:///") {
		d.client = dockerhttp.New(strings.TrimPrefix(socket, "unix://"))
	}
	return d
}

// ValidKey accepts workload keys from supported local runtime authorities.
func ValidKey(key string) bool {
	kind, id, _ := strings.Cut(key, ":")
	return kind == "docker" && fullDocker.MatchString(id) || kind == "systemd" && len(id) <= 255 && unitName.MatchString(id)
}

type identity struct {
	key, name, invocation, membership string
	pid                               int
	eligible                          bool
	limitation                        string
}

func dedicatedDockerCgroup(path, id string) bool {
	return fullDocker.MatchString(id) && filepath.IsAbs(path) && filepath.Clean(path) == path &&
		(filepath.Base(path) == "docker-"+id+".scope" || filepath.Base(path) == id && filepath.Base(filepath.Dir(path)) == "docker")
}

func (d *Directory) Resolve(ctx context.Context, key string) (egress.Target, error) {
	if !ValidKey(key) {
		return egress.Target{}, errs.Invalid("Invalid workload", "Select a full Docker container ID or a running systemd service.")
	}
	lookup := d.service
	if strings.HasPrefix(key, "docker:") {
		lookup = d.container
	}
	first, err := lookup(ctx, key)
	if err != nil {
		return egress.Target{}, err
	}
	b, err := bindProcess(first.pid)
	if err != nil {
		return egress.Target{}, err
	}
	defer b.close()
	second, err := lookup(ctx, key)
	if err != nil {
		return egress.Target{}, err
	}
	if first != second || !b.current(first.pid) {
		return egress.Target{}, errs.Conflict("Workload changed", "Refresh the workload before continuing.")
	}
	kind, id, _ := strings.Cut(key, ":")
	if kind == "docker" && !dedicatedDockerCgroup(b.membership, id) || kind == "systemd" && (first.membership != b.membership || filepath.Base(b.membership) != id) {
		return egress.Target{}, errs.Conflict("Workload identity is ambiguous", "A dedicated cgroup must match this runtime identity.")
	}
	gen := fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%s\x00%d", b.boot, key, first.invocation, b.inode)))
	return egress.Target{Key: key, Name: first.name, Kind: kind, Generation: gen, BootID: b.boot, Cgroup: filepath.Join(cgroupRoot, b.membership), Inode: b.inode, Enforceable: first.eligible, Limitation: first.limitation}, nil
}

// Verify re-resolves the target while the mutation owner holds its interprocess lock.
func (d *Directory) Verify(ctx context.Context, t egress.Target) error {
	if err := CheckRecoveryHost(); err != nil {
		return err
	}
	got, err := d.Resolve(ctx, t.Key)
	if err != nil {
		return err
	}
	if got.Generation != t.Generation || got.Cgroup != t.Cgroup || got.Inode != t.Inode || got.Enforceable != t.Enforceable {
		return errs.Conflict("Workload changed", "Review the current workload generation and its eligibility.")
	}
	return nil
}

type condition struct {
	Path             string
	Arguments, Flags []string
}

func hasGuard(list []condition, exe, owner, key string) bool {
	if len(list) == 0 || !filepath.IsAbs(exe) {
		return false
	}
	first := list[0]
	return first.Path == exe && slices.Equal(first.Flags, []string{"privileged"}) &&
		slices.Equal(first.Arguments, []string{exe, "egress-prepare", "-data", owner, "-target", key})
}
