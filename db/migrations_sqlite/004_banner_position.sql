-- +goose Up

ALTER TABLE users ADD COLUMN banner_pos_x REAL NOT NULL DEFAULT 50;
ALTER TABLE users ADD COLUMN banner_pos_y REAL NOT NULL DEFAULT 50;
ALTER TABLE users ADD COLUMN banner_zoom REAL NOT NULL DEFAULT 100;

-- +goose Down

ALTER TABLE users DROP COLUMN banner_zoom;
ALTER TABLE users DROP COLUMN banner_pos_y;
ALTER TABLE users DROP COLUMN banner_pos_x;
