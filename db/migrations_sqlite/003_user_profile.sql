-- +goose Up

ALTER TABLE users ADD COLUMN display_name TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN bio TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN avatar_image TEXT;
ALTER TABLE users ADD COLUMN avatar_image_source TEXT;
ALTER TABLE users ADD COLUMN banner_image TEXT;
ALTER TABLE users ADD COLUMN banner_image_source TEXT;

-- +goose Down

ALTER TABLE users DROP COLUMN banner_image_source;
ALTER TABLE users DROP COLUMN banner_image;
ALTER TABLE users DROP COLUMN avatar_image_source;
ALTER TABLE users DROP COLUMN avatar_image;
ALTER TABLE users DROP COLUMN bio;
ALTER TABLE users DROP COLUMN display_name;
