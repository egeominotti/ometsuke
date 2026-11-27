//go:build !linux

package workload

import "github.com/egeominotti/ometsuke/internal/domain/errs"

type binding struct {
	boot, membership string
	inode            uint64
}

func bindProcess(int) (*binding, error) { return nil, CheckRecoveryHost() }
func (*binding) current(int) bool       { return false }
func (*binding) close()                 {}
func CheckRecoveryHost() error {
	return errs.NotConfigured("Linux host required", "Use a local Linux cgroup v2 host for workload control.")
}
