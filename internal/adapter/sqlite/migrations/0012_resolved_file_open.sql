-- Pre-existing rendered arguments have no file type or completeness evidence.
ALTER TABLE entries ADD COLUMN resolved_file_open INTEGER NOT NULL DEFAULT 0;
