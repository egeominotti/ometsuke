-- Migration 0030: single-use consumption tracking for Four-Eyes enforcement gates.
ALTER TABLE four_eyes_seals ADD COLUMN consumed_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE four_eyes_seals ADD COLUMN consumed_by TEXT NOT NULL DEFAULT '';
