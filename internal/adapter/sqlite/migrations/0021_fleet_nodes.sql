CREATE TABLE IF NOT EXISTS fleet_nodes (
    id               TEXT PRIMARY KEY,
    hostname         TEXT NOT NULL,
    cluster          TEXT NOT NULL DEFAULT '',
    labels_json      TEXT NOT NULL DEFAULT '{}',
    tetragon_version TEXT NOT NULL DEFAULT '',
    kernel_version   TEXT NOT NULL DEFAULT '',
    caps_json        TEXT NOT NULL DEFAULT '[]',
    loss_count       INTEGER NOT NULL DEFAULT 0,
    last_seen_ns     INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS fleet_policies (
    name       TEXT NOT NULL,
    node_id    TEXT NOT NULL DEFAULT '',
    yaml_text  TEXT NOT NULL,
    mode       TEXT NOT NULL,
    revision   INTEGER NOT NULL DEFAULT 1,
    sealed_by  TEXT NOT NULL,
    reason     TEXT NOT NULL,
    updated_ns INTEGER NOT NULL,
    PRIMARY KEY (name, node_id)
);
