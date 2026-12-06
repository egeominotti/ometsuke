// Package sqlite is the SQLite persistence adapter behind port.UnitOfWork.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// readConns is how many read-only connections serve Read at once.
const readConns = 4

// readerWait is the acquisition budget for callers that supply no deadline.
// The query and its transaction continue under the caller's original context.
const readerWait = 5 * time.Second

var errReaderUnavailable = errs.Unavailable("The ledger is busy", "A read connection did not become available in time. Try the request again.")

// Store is a port.UnitOfWork backed by one SQLite database file in WAL mode:
// one connection writes, and a pool of read-only connections reads beside
// it, each read on its own snapshot, so reads never wait for a write.
type Store struct {
	path  string
	db    *sql.DB // the writer
	reads *sql.DB // the read-only pool
	wal   *walKeeper
}

var _ port.UnitOfWork = (*Store)(nil)

// Open opens the database at path, creating it and applying any pending
// migrations. It refuses a database whose schema is newer than this build
// knows. The database and its -wal and -shm files are made readable and
// writable by the owner only, whatever the umask.
//
// log receives the store's own warnings, such as a checkpoint of the
// write-ahead log that fails; nil means slog.Default().
func Open(path string, log *slog.Logger) (*Store, error) {
	if log == nil {
		log = slog.Default()
	}
	ms, err := loadMigrations(migrationFiles)
	if err != nil {
		return nil, err
	}
	if err := createOwnerOnly(path); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// One connection serializes the units of work in this process, so a
	// transaction that reads and then writes never fails to upgrade its lock:
	// the readers below never write, so no other connection can commit
	// between its read and its write (SQLITE_BUSY_SNAPSHOT).
	db.SetMaxOpenConns(1)
	if err := migrate(context.Background(), db, ms); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate %s: %w", path, err)
	}
	if err := restrictFiles(path); err != nil {
		db.Close()
		return nil, err
	}
	// The readers open after the migrations, on the file in WAL mode.
	reads, err := sql.Open("sqlite", dsn(path, readerPragmas))
	if err == nil {
		reads.SetMaxOpenConns(readConns)
		reads.SetMaxIdleConns(readConns)
		err = reads.PingContext(context.Background())
	}
	if err != nil {
		db.Close()
		if reads != nil {
			reads.Close()
		}
		return nil, fmt.Errorf("open %s for reading: %w", path, err)
	}
	return &Store{path: path, db: db, reads: reads, wal: newWALKeeper(db, path, log)}, nil
}

// The pragmas of each connection. WAL is a property of the file, set by
// the writer, which also caps the -wal file it leaves after a restart
// (walSizeLimit, wal.go). A reader opens the file read-only (mode=ro) and
// is query_only as well, so any write on it fails. Each
// connection's page cache may grow to 16 MiB, 8 times SQLite's default
// (measured: density over 300,000 entries 13% faster, the process tree 11%;
// 64 MiB gained nothing more), so at most 80 MiB for the five connections.
// synchronous stays at its default, FULL, and mmap_size at 0: neither
// NORMAL nor a 256 MiB map was faster in the benchmarks, so neither the
// durability of a commit nor the handling of I/O errors is traded away.
const (
	writerPragmas = "_txlock=immediate&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=cache_size(-16384)" +
		"&_pragma=journal_size_limit(8388608)" // walSizeLimit
	readerPragmas = "mode=ro&_pragma=query_only(1)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=cache_size(-16384)"
)

// dsn is the driver's file: URI for path, with pragmas. The path is
// percent-escaped, so a ?, # or % in it is part of the file name rather
// than the start of the query, a fragment or an escape.
func dsn(path, pragmas string) string {
	return "file:" + (&url.URL{Path: path}).EscapedPath() + "?" + pragmas
}

// Close stops the WAL checkpoints and closes the readers and the writer.
func (s *Store) Close() error {
	s.wal.close()
	return errors.Join(s.reads.Close(), s.db.Close())
}

// Do runs fn in one transaction: it commits when fn returns nil and rolls
// back otherwise, also when fn panics or ends its goroutine with
// runtime.Goexit. fn's error is returned unchanged. It waits for the
// writer, the one connection that writes, while another Do or a checkpoint
// holds it, and gives up when ctx ends (port.UnitOfWork: a Do inside a Do
// waits for itself until then).
func (s *Store) Do(ctx context.Context, fn func(port.Repos) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("begin: waiting for the writer ended with the context (is this Do nested inside another? the port forbids it): %w", err)
		}
		return fmt.Errorf("begin: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	txw := newTxn(tx)
	if err := fn(repos{tx: txw}); err != nil {
		return err
	}
	if err := txw.flushDensity(ctx); err != nil {
		return fmt.Errorf("flush density: %w", err)
	}
	committed = true // a failed Commit has already ended the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	s.wal.committed()
	return nil
}

// Read runs fn in a read transaction on a reader, inside the WAL gate (see
// wal.go). The snapshot it reads is taken at its first read. It always
// rolls back, as there is nothing to keep, and returns fn's error
// unchanged. TxOptions.ReadOnly only makes modernc begin a deferred
// transaction, which it does anyway; what refuses writes is the reader
// itself, opened read-only and query_only.
func (s *Store) Read(ctx context.Context, fn func(port.Repos) error) error {
	conn, err := s.reader(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return s.wal.read(ctx, func() error {
		tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return fmt.Errorf("begin read: %w", err)
		}
		defer tx.Rollback() //nolint:errcheck // nothing to keep
		return fn(repos{tx: newTxn(tx)})
	})
}

// readConn runs fn with a WAL-gated reader connection so walKeeper checkpoints can drain readers cleanly.
func (s *Store) readConn(ctx context.Context, fn func(*sql.Conn) error) error {
	conn, err := s.reader(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return s.wal.read(ctx, func() error { return fn(conn) })
}

// Reserve the connection before entering the WAL gate so queued requests
// do not count as active snapshots during a checkpoint.
func (s *Store) reader(ctx context.Context) (*sql.Conn, error) {
	wait := ctx
	if _, bounded := ctx.Deadline(); !bounded {
		var cancel context.CancelFunc
		wait, cancel = context.WithTimeoutCause(ctx, readerWait, errReaderUnavailable)
		defer cancel()
	}
	conn, err := s.reads.Conn(wait)
	if err != nil {
		if cause := context.Cause(wait); cause == errReaderUnavailable {
			return nil, cause
		}
		return nil, fmt.Errorf("acquire a ledger reader: %w", err)
	}
	return conn, nil
}
