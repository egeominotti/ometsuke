package policies

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// Import reads the policy directory once, before the supervisor starts.
func (s *Service) Import(ctx context.Context) error {
	if s.o.Dir == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.o.Dir, 0o700); err != nil {
		return fmt.Errorf("create policy directory: %w", err)
	}
	dir, err := os.OpenRoot(s.o.Dir)
	if err != nil {
		return fmt.Errorf("open policy directory: %w", err)
	}
	defer dir.Close()
	files, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return fmt.Errorf("read policy directory: %w", err)
	}
	for _, entry := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		ext := filepath.Ext(entry.Name())
		if !entry.Type().IsRegular() || (ext != ".yaml" && ext != ".yml") {
			continue
		}
		text, err := readPolicy(dir, entry.Name())
		if err != nil {
			s.log.Warn("policies: could not read a file", "file", entry.Name(), "err", err)
			continue
		}
		spec, problems := s.Validate(text)
		if !policy.ValidName(spec.Name) {
			s.log.Warn("policies: a file has no usable policy name", "file", entry.Name())
			continue
		}
		c := newCopy(spec, problems, s.clock())
		previous, err := s.copy(ctx, spec.Name)
		if err != nil {
			return err
		}
		if previous != nil {
			if previous.Hash == c.Hash {
				continue
			}
			if !previous.LoadedAt.IsZero() {
				s.log.Warn("policies: a changed file did not replace a loaded copy", "file", entry.Name(), "name", spec.Name)
				continue
			}
		}
		if err := s.keep(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

func readPolicy(dir *os.Root, name string) (string, error) {
	listed, err := dir.Lstat(name)
	if err != nil {
		return "", err
	}
	if !listed.Mode().IsRegular() {
		return "", errors.New("not a regular file")
	}
	f, err := dir.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(listed, info) {
		return "", errors.New("the file changed before it was opened")
	}
	data, err := io.ReadAll(io.LimitReader(f, policy.MaxTextBytes+1))
	if len(data) > policy.MaxTextBytes {
		return "", errors.New("larger than 256 KiB")
	}
	return string(data), err
}
