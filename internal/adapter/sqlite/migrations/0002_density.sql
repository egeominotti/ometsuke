-- Density counts entries by severity over a time range; this index answers it
-- from the index alone.
CREATE INDEX entries_at_severity ON entries (at, severity);
