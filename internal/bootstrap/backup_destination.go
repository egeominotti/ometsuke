package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

var errBackupInside = errors.New("choose a backup destination outside the source data directory")

// Filesystem identities also cover case aliases and bind mounts. A bind of
// just a nested source directory exposes none of its original ancestors, so
// compare destination ancestors with directories throughout the source tree.
func checkBackupDestination(ctx context.Context, data, parent string) error {
	var ancestors []os.FileInfo
	for dir := parent; ; dir = filepath.Dir(dir) {
		st, err := os.Stat(dir)
		if err != nil {
			return err
		}
		ancestors = append(ancestors, st)
		if filepath.Dir(dir) == dir {
			break
		}
	}
	var checkTree func(string, []os.FileInfo) error
	checkTree = func(path string, branch []os.FileInfo) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		st, err := os.Stat(path)
		if err != nil {
			return err
		}
		same := func(other os.FileInfo) bool { return os.SameFile(st, other) }
		if slices.ContainsFunc(ancestors, same) {
			return errBackupInside
		}
		if slices.ContainsFunc(branch, same) {
			return nil // recursive bind mount
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		branch = append(branch, st)
		for _, e := range entries {
			if e.IsDir() {
				if err := checkTree(filepath.Join(path, e.Name()), branch); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return checkTree(data, nil)
}
