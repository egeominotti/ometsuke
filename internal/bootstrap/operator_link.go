package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const operatorLinkName = "operator.url"

var issuedKey = regexp.MustCompile(`^[A-Za-z0-9]{26,128}$`)

func requirePrivateDataDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm() != 0o700 {
		return errors.New("file mode requires a data directory with permissions 0700")
	}
	return checkOwner(dir, info, os.Geteuid())
}

// publishOperatorLink runs in the verified private directory under its lock.
// Only a previous private link left by a crashed daemon can be replaced.
func publishOperatorLink(dir, link string) (func(), error) {
	path := filepath.Join(dir, operatorLinkName)
	mode, previous, err := ReadLocalFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, err
	case !mode.IsRegular() || mode.Perm() != 0o600 || !previousOperatorLink(string(previous)):
		return nil, fmt.Errorf("refusing to replace an unrelated %s", operatorLinkName)
	}
	f, err := os.CreateTemp(dir, ".operator-link-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return nil, err
	}
	_, writeErr := fmt.Fprintln(f, link)
	info, statErr := f.Stat()
	if err := errors.Join(writeErr, statErr, f.Sync(), f.Close()); err != nil {
		return nil, err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return nil, err
	}
	if err := syncParentDir(path); err != nil {
		return nil, err
	}
	return func() {
		if current, err := os.Lstat(path); err == nil && os.SameFile(info, current) {
			_ = os.Remove(path)
		}
	}, nil
}

func previousOperatorLink(data string) bool {
	address, key, ok := strings.Cut(strings.TrimSuffix(data, "\n"), "/#k=")
	host, http := strings.CutPrefix(address, "http://")
	return ok && http && issuedKey.MatchString(key) && ValidateListen(host) == nil
}
