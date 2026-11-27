-- Webhook receipts already live on alerts. Additional rows exist only when
-- the corresponding channel was enabled at the first insertion of the alert.
CREATE TABLE alert_deliveries (
    alert_id TEXT NOT NULL REFERENCES alerts(id) ON DELETE CASCADE,
    channel TEXT NOT NULL CHECK (channel IN ('email','telegram')),
    state TEXT NOT NULL CHECK (state IN ('pending','delivered','failed','disabled')),
    attempts INTEGER NOT NULL,
    next_attempt INTEGER NOT NULL,
    PRIMARY KEY (alert_id, channel)
);
CREATE INDEX alert_deliveries_due ON alert_deliveries(channel, next_attempt, alert_id) WHERE state='pending';
