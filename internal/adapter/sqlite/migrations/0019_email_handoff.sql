-- Rebuild the receipt table to extend its state constraint. Existing rows
-- keep their original delivery state, retry count and next due time.
ALTER TABLE alert_deliveries RENAME TO alert_deliveries_previous;
CREATE TABLE alert_deliveries (
    alert_id TEXT NOT NULL REFERENCES alerts(id) ON DELETE CASCADE,
    channel TEXT NOT NULL CHECK (channel IN ('email','telegram')),
    state TEXT NOT NULL CHECK (state IN ('pending','delivered','failed','disabled','uncertain')),
    attempts INTEGER NOT NULL,
    next_attempt INTEGER NOT NULL,
    attempt_revision TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (alert_id, channel),
    CHECK ((state = 'uncertain' AND channel = 'email' AND attempts > 0
            AND next_attempt = 0 AND attempt_revision <> '')
        OR (state <> 'uncertain' AND attempt_revision = ''))
);
INSERT INTO alert_deliveries (alert_id,channel,state,attempts,next_attempt)
    SELECT alert_id,channel,state,attempts,next_attempt FROM alert_deliveries_previous;
DROP TABLE alert_deliveries_previous;
CREATE INDEX alert_deliveries_due ON alert_deliveries(channel,next_attempt,alert_id) WHERE state='pending';
CREATE INDEX alert_uncertain_email ON alert_deliveries(alert_id) WHERE channel='email' AND state='uncertain';
