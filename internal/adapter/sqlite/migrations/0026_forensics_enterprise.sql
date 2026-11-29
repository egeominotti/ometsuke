-- Persistent DFIR/hardening baseline history, operator IOC watchlist, and fleet-wide forensics summaries.
CREATE TABLE dfir_snapshots (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    captured_at    INTEGER NOT NULL,
    hostname       TEXT    NOT NULL,
    risk_score     INTEGER NOT NULL,
    kernel_taint   INTEGER NOT NULL,
    findings_count INTEGER NOT NULL,
    chain_sha256   TEXT    NOT NULL,
    payload_json   TEXT    NOT NULL
);
CREATE INDEX dfir_snapshots_at ON dfir_snapshots (captured_at DESC, id DESC);

CREATE TABLE hardening_snapshots (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    captured_at   INTEGER NOT NULL,
    hostname      TEXT    NOT NULL,
    score_percent INTEGER NOT NULL,
    hardened      INTEGER NOT NULL,
    exposed       INTEGER NOT NULL,
    payload_json  TEXT    NOT NULL
);
CREATE INDEX hardening_snapshots_at ON hardening_snapshots (captured_at DESC, id DESC);

CREATE TABLE ioc_watchlist (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    kind       TEXT    NOT NULL,
    value      TEXT    NOT NULL,
    label      TEXT    NOT NULL,
    severity   TEXT    NOT NULL,
    mitre      TEXT    NOT NULL,
    source     TEXT    NOT NULL,
    created_at INTEGER NOT NULL,
    UNIQUE(kind, value)
);
CREATE INDEX ioc_watchlist_kind ON ioc_watchlist (kind);

CREATE TABLE fleet_forensics (
    node_id         TEXT    PRIMARY KEY,
    hostname        TEXT    NOT NULL,
    updated_at      INTEGER NOT NULL,
    dfir_risk_score INTEGER NOT NULL,
    kernel_taint    INTEGER NOT NULL,
    dfir_findings   INTEGER NOT NULL,
    hardening_score INTEGER NOT NULL,
    chain_sha256    TEXT    NOT NULL,
    payload_json    TEXT    NOT NULL
);
CREATE INDEX fleet_forensics_updated ON fleet_forensics (updated_at DESC);
