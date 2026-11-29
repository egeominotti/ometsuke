//go:build !linux

package hostinfo

import (
	"os"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/forensics"
)

// ReadBinaryFIM reports live=false on non-Linux hosts.
func ReadBinaryFIM(baseline map[string]string) forensics.FIMReport {
	host, _ := os.Hostname()
	return forensics.BuildFIMReport(time.Now().UTC(), host, false, nil, baseline)
}
