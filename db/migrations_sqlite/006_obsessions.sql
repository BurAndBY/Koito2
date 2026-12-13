-- +goose Up

CREATE TABLE IF NOT EXISTS obsessions (
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    track_id   INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    reason     TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_obsessions_user_id ON obsessions(user_id);
CREATE INDEX IF NOT EXISTS idx_obsessions_user_created ON obsessions(user_id, created_at DESC);

-- +goose Down

DROP TABLE IF EXISTS obsessions;
