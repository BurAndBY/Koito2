-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS lfm_auth_tokens (
    token TEXT PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_lfm_auth_tokens_expires ON lfm_auth_tokens(expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS lfm_auth_tokens;
-- +goose StatementEnd
