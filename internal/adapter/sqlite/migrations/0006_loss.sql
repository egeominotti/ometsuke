-- Each rise of a stage's lost counter that the health sampler saw: when it
-- was first seen, the stage, and how many more were lost. Rows are only
-- added; seq keeps the order of two rises seen in one sample.
CREATE TABLE loss_events (
    seq   INTEGER PRIMARY KEY,
    at    INTEGER NOT NULL,
    stage TEXT    NOT NULL,
    lost  INTEGER NOT NULL CHECK (lost >= 0)
);
CREATE INDEX loss_events_at ON loss_events (at, seq);
