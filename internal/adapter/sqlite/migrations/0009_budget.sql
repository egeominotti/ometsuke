-- What the judges and the language model cost, per UTC day, in millionths
-- of a US dollar. The cap is configuration, not data, so it is not kept.
CREATE TABLE budget_days (
    date  TEXT PRIMARY KEY,
    spent INTEGER NOT NULL CHECK (spent >= 0)
);
