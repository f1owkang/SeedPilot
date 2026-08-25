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
