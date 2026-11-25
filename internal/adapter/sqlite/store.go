// Package sqlite is the SQLite persistence adapter behind port.UnitOfWork.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// Store is a port.UnitOfWork backed by one SQLite database file.
type Store struct {
	db *sql.DB
}

var _ port.UnitOfWork = (*Store)(nil)

// Open opens the database at path, creating it and applying any pending
// migrations. It refuses a database whose schema is newer than this build
// knows. The database and its -wal and -shm files are made readable and
// writable by the owner only, whatever the umask.
func Open(path string) (*Store, error) {
	ms, err := loadMigrations(migrationFiles)
	if err != nil {
		return nil, err
	}
	if err := createOwnerOnly(path); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// One connection serializes the units of work in this process, so a
	// transaction that reads and then writes never fails to upgrade its lock.
	db.SetMaxOpenConns(1)
	if err := migrate(context.Background(), db, ms); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate %s: %w", path, err)
	}
	if err := restrictFiles(path); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// dsn is the driver's file: URI for path, with the store's pragmas. The path
// is percent-escaped, so a ?, # or % in it is part of the file name rather
// than the start of the query, a fragment or an escape.
func dsn(path string) string {
	return "file:" + (&url.URL{Path: path}).EscapedPath() +
		"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Do runs fn in one transaction: it commits when fn returns nil and rolls
// back otherwise, also when fn panics or ends its goroutine with
// runtime.Goexit. fn's error is returned unchanged.
func (s *Store) Do(ctx context.Context, fn func(port.Repos) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := fn(repos{tx: tx}); err != nil {
		return err
	}
	committed = true // a failed Commit has already ended the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// querier is the part of *sql.Tx the repositories use.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type repos struct{ tx querier }

func (r repos) Entries() port.EntryRepository        { return entryRepo(r) }
func (r repos) Processes() port.ProcessRepository    { return processRepo(r) }
func (r repos) Containers() port.ContainerRepository { return containerRepo(r) }
