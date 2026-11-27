-- Previously saved egress evidence uses RFC3339Nano with a fixed UTC instant.
-- Keep the original alert time for its notification and index its latest activity separately.
ALTER TABLE alerts ADD COLUMN egress_last INTEGER;
WITH stored AS (
    SELECT id, json_extract(egress, '$.Last') AS instant FROM alerts WHERE egress IS NOT NULL
), parts AS (
    SELECT id, substr(instant, 1, 19) AS seconds,
        CASE WHEN substr(instant, -1) = 'Z' THEN 'Z' ELSE substr(instant, -6) END AS zone,
        CASE WHEN substr(instant, 20, 1) = '.'
            THEN substr(instant, 21, length(instant) - 20 -
                CASE WHEN substr(instant, -1) = 'Z' THEN 1 ELSE 6 END)
            ELSE '' END AS fraction
    FROM stored
)
UPDATE alerts SET egress_last =
    unixepoch(parts.seconds || parts.zone) * 1000000000 +
    CAST(substr(parts.fraction || '000000000', 1, 9) AS INTEGER)
FROM parts WHERE alerts.id = parts.id;
CREATE INDEX alerts_activity ON alerts(COALESCE(egress_last, observed_at) DESC, id DESC);

-- Repeated invocations of a key share a single inventory row. Explicit history
-- remains accessible through the unique generation index on egress_profiles.
CREATE TABLE egress_latest (key TEXT PRIMARY KEY, profile_id INTEGER NOT NULL UNIQUE);
INSERT INTO egress_latest SELECT key, max(rowid) FROM egress_profiles GROUP BY key;
CREATE TRIGGER egress_latest_insert AFTER INSERT ON egress_profiles BEGIN
    INSERT INTO egress_latest(key, profile_id) VALUES (NEW.key, NEW.rowid)
        ON CONFLICT(key) DO UPDATE SET profile_id=excluded.profile_id;
END;
CREATE INDEX egress_draft_name ON egress_profiles(json_extract(target, '$.Kind'), json_extract(target, '$.Name'));
