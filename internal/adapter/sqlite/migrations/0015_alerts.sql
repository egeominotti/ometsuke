CREATE TABLE alerts (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    observed_at INTEGER NOT NULL,
    evidence TEXT NOT NULL,
    state TEXT NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX alerts_recent ON alerts(observed_at DESC, id DESC);
CREATE INDEX alerts_due ON alerts(next_attempt, observed_at, id) WHERE state = 'pending';
CREATE INDEX entries_signal_peer ON entries(node, proc_exec_id, proc_binary, kind, at DESC, id DESC)
    WHERE kind = 'exec' OR hook = 'tcp_connect';
