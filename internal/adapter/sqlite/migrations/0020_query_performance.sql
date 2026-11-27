-- Improve filtered ledger listing order, narrow alert peer indexing to
-- temporary binaries, accelerate high-severity and non-lifecycle filters, and
-- maintain a 30-second density rollup table.

DROP INDEX IF EXISTS entries_container_at;
CREATE INDEX entries_container_at ON entries (container_id, at DESC, id DESC);

DROP INDEX IF EXISTS entries_policy_at;
CREATE INDEX entries_policy_at ON entries (policy, at DESC, id DESC);

DROP INDEX IF EXISTS entries_signal_peer;
CREATE INDEX entries_signal_peer ON entries (node, proc_exec_id, proc_binary, kind, at DESC, id DESC)
    WHERE (kind = 'exec' OR hook = 'tcp_connect')
      AND (proc_binary GLOB '/tmp/*' OR proc_binary GLOB '/var/tmp/*' OR proc_binary GLOB '/dev/shm/*');

CREATE INDEX entries_high_at_id ON entries (at DESC, id DESC)
    WHERE severity >= 3;

CREATE INDEX entries_signal_kind_at_id ON entries (kind, at DESC, id DESC)
    WHERE kind NOT IN ('exec', 'exit');

CREATE TABLE entry_density_30s (
    slot     INTEGER NOT NULL,
    severity INTEGER NOT NULL,
    n        INTEGER NOT NULL,
    PRIMARY KEY (slot, severity)
) WITHOUT ROWID;

INSERT INTO entry_density_30s (slot, severity, n)
SELECT CASE WHEN at >= 0 THEN at / 30000000000 ELSE (at - 29999999999) / 30000000000 END,
       severity,
       COUNT(*)
FROM entries
GROUP BY 1, 2;
