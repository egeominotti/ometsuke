-- Migration 0031: include cluster in fleet_policies PRIMARY KEY so global and
-- per-cluster assignments for the same policy name do not overwrite each other.

CREATE TABLE fleet_policies_v2 (
    name       TEXT    NOT NULL,
    node_id    TEXT    NOT NULL DEFAULT '',
    cluster    TEXT    NOT NULL DEFAULT '',
    yaml_text  TEXT    NOT NULL,
    mode       TEXT    NOT NULL,
    revision   INTEGER NOT NULL DEFAULT 1,
    sealed_by  TEXT    NOT NULL,
    reason     TEXT    NOT NULL,
    updated_ns INTEGER NOT NULL,
    PRIMARY KEY (name, node_id, cluster)
);

INSERT INTO fleet_policies_v2 (name, node_id, cluster, yaml_text, mode, revision, sealed_by, reason, updated_ns)
SELECT name, node_id, cluster, yaml_text, mode, revision, sealed_by, reason, updated_ns
FROM fleet_policies;

DROP TABLE fleet_policies;
ALTER TABLE fleet_policies_v2 RENAME TO fleet_policies;
CREATE INDEX fleet_policies_cluster ON fleet_policies (cluster, node_id);
