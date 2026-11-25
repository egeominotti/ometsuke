-- The process tree reads a container's most recently started processes,
-- at most a limit of them. This index holds them in that order, so the
-- read walks only the processes it returns instead of sorting all of the
-- container's. It also serves every lookup by container ID the old
-- index served, which it replaces.
CREATE INDEX processes_container_started ON processes (container_id, started DESC, exec_id DESC);
DROP INDEX processes_container;
