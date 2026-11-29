-- Four-Eyes (two-person) cryptographic human seal approvals.

CREATE TABLE four_eyes_seals (
    id              TEXT    PRIMARY KEY,
    kind            TEXT    NOT NULL,
    subject         TEXT    NOT NULL,
    node_id         TEXT    NOT NULL DEFAULT '',
    payload_sha256  TEXT    NOT NULL,
    reason          TEXT    NOT NULL,
    status          TEXT    NOT NULL,
    requested_by    TEXT    NOT NULL,
    requested_at    INTEGER NOT NULL,
    expires_at      INTEGER NOT NULL,
    challenge_hex   TEXT    NOT NULL,
    cosigned_by     TEXT    NOT NULL DEFAULT '',
    cosigned_at     INTEGER NOT NULL DEFAULT 0,
    cosign_reason   TEXT    NOT NULL DEFAULT '',
    signature_alg   TEXT    NOT NULL DEFAULT '',
    public_key_hex  TEXT    NOT NULL DEFAULT '',
    signature_hex   TEXT    NOT NULL DEFAULT '',
    verified_crypto INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX four_eyes_seals_status_at ON four_eyes_seals (status, requested_at DESC);
CREATE INDEX four_eyes_seals_exp ON four_eyes_seals (expires_at DESC);
