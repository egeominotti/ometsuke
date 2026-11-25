CREATE TABLE entries (
    id                TEXT PRIMARY KEY,
    severity          INTEGER NOT NULL,
    at                INTEGER NOT NULL,
    node              TEXT NOT NULL,
    kind              TEXT NOT NULL,
    proc_exec_id      TEXT NOT NULL,
    proc_parent       TEXT NOT NULL,
    proc_pid          INTEGER NOT NULL,
    proc_uid          INTEGER NOT NULL,
    proc_binary       TEXT NOT NULL,
    proc_args         TEXT NOT NULL,
    container_id      TEXT NOT NULL,
    proc_in_init_tree INTEGER NOT NULL,
    proc_started      INTEGER NOT NULL,
    hook              TEXT NOT NULL,
    args              TEXT NOT NULL,
    policy            TEXT NOT NULL,
    tags              TEXT NOT NULL,
    action            TEXT NOT NULL,
    gaps              TEXT NOT NULL,
    exit_signal       TEXT NOT NULL
);

CREATE INDEX entries_at_id ON entries (at DESC, id DESC);
CREATE INDEX entries_container_at ON entries (container_id, at DESC);
CREATE INDEX entries_policy_at ON entries (policy, at DESC);

CREATE TABLE processes (
    exec_id      TEXT PRIMARY KEY,
    parent       TEXT NOT NULL,
    pid          INTEGER NOT NULL,
    uid          INTEGER NOT NULL,
    binary       TEXT NOT NULL,
    args         TEXT NOT NULL,
    container_id TEXT NOT NULL,
    in_init_tree INTEGER NOT NULL,
    started      INTEGER NOT NULL,
    exited       INTEGER NOT NULL,
    exit_signal  TEXT NOT NULL
);

CREATE INDEX processes_container ON processes (container_id);

CREATE TABLE containers (
    id    TEXT PRIMARY KEY,
    name  TEXT NOT NULL,
    image TEXT NOT NULL
);
