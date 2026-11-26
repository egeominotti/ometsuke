-- The first two deployed v13 layouts recorded only completed calls.
-- SQLite keeps the row ID. A slash distinguishes these historical keys
-- from the random keys generated for live operations.
ALTER TABLE model_calls ADD COLUMN call_key TEXT NOT NULL DEFAULT '';
UPDATE model_calls SET call_key = 'v13/' || id;
CREATE UNIQUE INDEX model_calls_key ON model_calls(call_key);
ALTER TABLE model_calls ADD COLUMN duration_known INTEGER NOT NULL DEFAULT 1;
