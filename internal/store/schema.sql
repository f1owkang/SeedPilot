CREATE TABLE IF NOT EXISTS reseed_results (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    info_hash TEXT NOT NULL,
    source TEXT NOT NULL,
    matched_hash TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    size_bytes INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    message TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_reseed_pair ON reseed_results(info_hash, matched_hash);
CREATE INDEX IF NOT EXISTS idx_reseed_status ON reseed_results(status);
CREATE INDEX IF NOT EXISTS idx_reseed_created ON reseed_results(created_at);
CREATE TABLE IF NOT EXISTS mapping_records (
    hash_a TEXT NOT NULL,
    hash_b TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL DEFAULT '',
    sig BLOB NOT NULL,
    first_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (hash_a, hash_b)
);
CREATE INDEX IF NOT EXISTS idx_mapping_first_seen ON mapping_records(first_seen);
