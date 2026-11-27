package porttest

import (
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"testing"
)

func TestEgressContracts(t *testing.T) {
	target := egress.Target{Key: "systemd:example.service", Generation: "one", Cgroup: "/sys/fs/cgroup/example", Inode: 1}
	RunEgressTargetsContract(t, &EgressTargets{Targets: []egress.Target{target}}, target.Key)
	RunEgressKernelContract(t, NewEgressKernel(), target)
}
