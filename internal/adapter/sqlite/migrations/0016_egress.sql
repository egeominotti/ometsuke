CREATE TABLE egress_profiles (
    key TEXT NOT NULL,
    generation TEXT NOT NULL,
    target TEXT NOT NULL,
    profile TEXT NOT NULL,
    watched INTEGER NOT NULL,
    history TEXT NOT NULL DEFAULT '{}',
    UNIQUE (key, generation)
);
CREATE INDEX egress_watched ON egress_profiles(watched) WHERE watched = 1;
CREATE TABLE egress_operations (id TEXT PRIMARY KEY, operation TEXT NOT NULL);
ALTER TABLE alerts ADD COLUMN egress TEXT;
