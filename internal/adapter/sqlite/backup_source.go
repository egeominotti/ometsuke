package sqlite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// cold is true only while the caller holds an exclusive lock preventing daemon
// startup. A clean ledger can then be read without creating WAL sidecars. A
// crash-recovery ledger is copied privately, so SQLite can rebuild the WAL
// index or recover a hot rollback journal without changing the source files.
func backupSource(ctx context.Context, path, stage string, cold bool) (string, error) {
	if !cold {
		// A writer crash can make this the first reader of the WAL index.
		// SQLite must then reconstruct any needed index in private memory.
		return dsn(path, readerPragmas+"&readonly_shm=1"), nil
	}
	var sidecars []string
	for _, suffix := range []string{"-wal", "-journal"} {
		st, err := os.Lstat(path + suffix)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !st.Mode().IsRegular() {
			return "", fmt.Errorf("source SQLite %s must be a regular file", suffix)
		}
		sidecars = append(sidecars, suffix)
	}
	if len(sidecars) == 0 {
		return dsn(path, readerPragmas+"&immutable=1"), nil
	}
	tmp := filepath.Join(stage, "recovery.db")
	for _, suffix := range append(sidecars, "") {
		if err := copyColdFile(ctx, path+suffix, tmp+suffix); err != nil {
			return "", err
		}
	}
	return dsn(tmp, "mode=rw&_pragma=query_only(1)"), nil
}

func copyColdFile(ctx context.Context, src, dest string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, fileMode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	for ctx.Err() == nil {
		_, err := io.CopyN(out, in, 1<<20)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}
