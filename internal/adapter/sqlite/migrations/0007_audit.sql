-- The audit log: every seal a person gave and every act Ometsuke did by
-- itself. It is append-only: the triggers refuse any change and any
-- removal, also through a REPLACE, which would otherwise remove the row it
-- replaces without firing the delete trigger. AUTOINCREMENT never uses an
-- ID twice, so a record removed past the triggers leaves a gap in the IDs
-- the export shows. Times are UTC nanoseconds.
CREATE TABLE audit (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    at            INTEGER NOT NULL,
    actor_kind    TEXT    NOT NULL,
    actor_name    TEXT    NOT NULL,
    verdict       TEXT    NOT NULL,
    action        TEXT    NOT NULL,
    subject       TEXT    NOT NULL,
    detail        TEXT    NOT NULL,
    reason        TEXT    NOT NULL,
    reason_source TEXT    NOT NULL
);
CREATE INDEX audit_at ON audit (at, id);
CREATE TRIGGER audit_no_update BEFORE UPDATE ON audit
BEGIN
    SELECT RAISE(ABORT, 'the audit log is append-only');
END;
CREATE TRIGGER audit_no_delete BEFORE DELETE ON audit
BEGIN
    SELECT RAISE(ABORT, 'the audit log is append-only');
END;
CREATE TRIGGER audit_no_replace BEFORE INSERT ON audit
WHEN EXISTS (SELECT 1 FROM audit WHERE id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'the audit log is append-only');
END;
