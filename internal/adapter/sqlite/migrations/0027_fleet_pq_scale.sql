-- Post-Quantum Zero-Trust fleet enrollment, per-node credentials, infinite-node indexing,
-- dynamic cluster policy targeting, and node-scoped DFIR/hardening/process tracking.

CREATE TABLE fleet_enrollment_tokens (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    token_hash  TEXT    NOT NULL UNIQUE,
    label       TEXT    NOT NULL DEFAULT '',
    cluster     TEXT    NOT NULL DEFAULT '',
    labels_json TEXT    NOT NULL DEFAULT '{}',
    max_uses    INTEGER NOT NULL DEFAULT 1,
    uses_count  INTEGER NOT NULL DEFAULT 0,
    expires_at  INTEGER NOT NULL,
    created_by  TEXT    NOT NULL,
    created_at  INTEGER NOT NULL,
    revoked_at  INTEGER
);
CREATE INDEX fleet_enrollment_tokens_exp ON fleet_enrollment_tokens (expires_at DESC);

CREATE TABLE fleet_node_credentials (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    node_id              TEXT    NOT NULL,
    token_hash           TEXT    NOT NULL UNIQUE,
    pub_ed25519          TEXT    NOT NULL,
    pub_mldsa65          TEXT    NOT NULL,
    pub_hpke             TEXT    NOT NULL,
    crypto_suite         TEXT    NOT NULL,
    tls_kex              TEXT    NOT NULL DEFAULT '',
    agent_version        TEXT    NOT NULL DEFAULT '',
    allow_remote_actions INTEGER NOT NULL DEFAULT 0,
    enrolled_at          INTEGER NOT NULL,
    rotated_at           INTEGER,
    revoked_at           INTEGER
);
CREATE UNIQUE INDEX fleet_cred_active_node ON fleet_node_credentials (node_id) WHERE revoked_at IS NULL;
CREATE INDEX fleet_cred_token_active ON fleet_node_credentials (token_hash) WHERE revoked_at IS NULL;

CREATE INDEX fleet_nodes_cluster_seen ON fleet_nodes (cluster, last_seen_ns DESC, id ASC);
CREATE INDEX fleet_nodes_seen_id ON fleet_nodes (last_seen_ns DESC, id ASC);

ALTER TABLE fleet_policies ADD COLUMN cluster TEXT NOT NULL DEFAULT '';
CREATE INDEX fleet_policies_cluster ON fleet_policies (cluster, node_id);

ALTER TABLE dfir_snapshots ADD COLUMN node_id TEXT NOT NULL DEFAULT '';
CREATE INDEX dfir_snapshots_node_at ON dfir_snapshots (node_id, captured_at DESC, id DESC);

ALTER TABLE hardening_snapshots ADD COLUMN node_id TEXT NOT NULL DEFAULT '';
CREATE INDEX hardening_snapshots_node_at ON hardening_snapshots (node_id, captured_at DESC, id DESC);

ALTER TABLE processes ADD COLUMN node TEXT NOT NULL DEFAULT '';
CREATE INDEX processes_node_container ON processes (node, container_id);

ALTER TABLE containers ADD COLUMN node TEXT NOT NULL DEFAULT '';
CREATE INDEX containers_node ON containers (node);
