-- The few values Ometsuke itself sets, by key: the socket the first run
-- connected to, so that the next start connects to it again.
CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
