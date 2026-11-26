package sqlite

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestLegacyFileOpenRemainsVisibleWithoutAuthorizingAnExactFileTarget(t *testing.T) {
	migrations, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(t.Context(), db, migrations[:11]); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(t.Context(), `INSERT INTO entries (id,severity,at,node,kind,proc_exec_id,proc_parent,proc_pid,proc_uid,proc_binary,proc_args,container_id,proc_in_init_tree,proc_started,hook,args,policy,tags,action,gaps,exit_signal) VALUES ('legacy',0,10,'host','kprobe','exec','',1,0,'/usr/bin/helper','','',0,0,'security_file_open','["/etc/shadow"]','','[]','','[]','')`)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Read(t.Context(), func(r port.Repos) error {
		e, err := r.Entries().Get(t.Context(), "legacy")
		if err != nil {
			return err
		}
		_, target := ledger.WatchTarget(e)
		if len(e.Args) != 1 || e.Args[0] != "/etc/shadow" || target != "" || len(ledger.ThreatSignals([]ledger.Entry{e})) != 0 {
			t.Fatal("legacy path was hidden or treated as qualified")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
