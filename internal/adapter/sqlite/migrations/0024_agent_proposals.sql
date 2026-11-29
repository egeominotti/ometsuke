-- Non-enforcing agent policy drafts and case recommendations (A-4/A-5).
-- Stored outside kept_policies so reconciliation never auto-loads unproven agent drafts.
CREATE TABLE agent_policy_drafts (
    name       TEXT    PRIMARY KEY,
    agent_name TEXT    NOT NULL,
    yaml       TEXT    NOT NULL,
    reason     TEXT    NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE TABLE case_recommendations (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    case_id    INTEGER NOT NULL,
    agent_name TEXT    NOT NULL,
    verdict    TEXT    NOT NULL CHECK (verdict IN ('approved', 'rejected', 'review')),
    summary    TEXT    NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE INDEX case_recommendations_case ON case_recommendations (case_id, created_at DESC, id DESC);
