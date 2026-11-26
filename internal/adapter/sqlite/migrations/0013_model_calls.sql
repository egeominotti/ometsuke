CREATE TABLE model_calls (
  id INTEGER PRIMARY KEY, call_key TEXT NOT NULL UNIQUE,
  started_at INTEGER NOT NULL, duration_ms INTEGER NOT NULL, duration_known INTEGER NOT NULL, http_attempts INTEGER NOT NULL,
  protocol TEXT NOT NULL, model TEXT NOT NULL, operation TEXT NOT NULL, outcome TEXT NOT NULL,
  input_tokens INTEGER NOT NULL, input_source TEXT NOT NULL,
  output_tokens INTEGER NOT NULL, output_source TEXT NOT NULL,
  estimated_cost_micros INTEGER NOT NULL, cost_complete INTEGER NOT NULL
);
CREATE INDEX model_calls_time ON model_calls(started_at, id);
