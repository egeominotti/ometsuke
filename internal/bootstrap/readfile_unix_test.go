//go:build linux || darwin

package bootstrap

import (
	"io/fs"
	"strings"
	"syscall"
	"testing"
	"time"
)

// statInfo is an fs.FileInfo whose Sys is a Stat_t with the given owner.
type statInfo struct{ uid uint32 }

func (statInfo) Name() string       { return "ometsuke.env" }
func (statInfo) Size() int64        { return 0 }
func (statInfo) Mode() fs.FileMode  { return 0o600 }
func (statInfo) ModTime() time.Time { return time.Time{} }
func (statInfo) IsDir() bool        { return false }
func (s statInfo) Sys() any         { return &syscall.Stat_t{Uid: s.uid} }

func TestCheckOwner(t *testing.T) {
	for _, tc := range []struct {
		owner uint32
		euid  int
		ok    bool
	}{
		{501, 501, true},
		{0, 501, true},
		{4242, 501, false},
		{4242, 0, false},
	} {
		err := checkOwner("/etc/ometsuke/ometsuke.env", statInfo{uid: tc.owner}, tc.euid)
		if tc.ok && err != nil {
			t.Errorf("owner %d, euid %d: %v", tc.owner, tc.euid, err)
		}
		if !tc.ok && (err == nil || !strings.Contains(err.Error(), "/etc/ometsuke/ometsuke.env is owned by another account")) {
			t.Errorf("owner %d, euid %d: err = %v, want a refusal", tc.owner, tc.euid, err)
		}
	}
}
