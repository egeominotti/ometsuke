-- Add cryptographic SHA-256 hash-chain columns to the append-only audit log.
-- Legacy rows retain empty hashes; every row appended after this migration
-- links to the previous row's row_hash (or genesis for the first chained row).
ALTER TABLE audit ADD COLUMN prev_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE audit ADD COLUMN row_hash  TEXT NOT NULL DEFAULT '';
