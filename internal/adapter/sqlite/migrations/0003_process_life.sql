-- What the first run on real Tetragon (v1.8.0) asked for: the exit status,
-- the working directory and the audit user of a process, the exec that
-- replaced an image in the same process, and whether a process record comes
-- from its own exec event. NULL in auid and exit_status means absent.
ALTER TABLE entries ADD COLUMN proc_cwd TEXT NOT NULL DEFAULT '';
ALTER TABLE entries ADD COLUMN proc_auid INTEGER;
ALTER TABLE entries ADD COLUMN exit_status INTEGER;

ALTER TABLE processes ADD COLUMN cwd TEXT NOT NULL DEFAULT '';
ALTER TABLE processes ADD COLUMN auid INTEGER;
ALTER TABLE processes ADD COLUMN exit_status INTEGER;
ALTER TABLE processes ADD COLUMN replaced_by TEXT NOT NULL DEFAULT '';
ALTER TABLE processes ADD COLUMN exec_seen INTEGER NOT NULL DEFAULT 0;
