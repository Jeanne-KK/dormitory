-- +goose Up
ALTER TABLE users
    MODIFY COLUMN role ENUM('user', 'tenant', 'owner', 'admin') NOT NULL DEFAULT 'user';

ALTER TABLE users
    ADD COLUMN phone VARCHAR(32) NULL AFTER role,
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE AFTER phone,
    ADD COLUMN last_login_at TIMESTAMP NULL AFTER is_active,
    ADD COLUMN deleted_at TIMESTAMP NULL AFTER last_login_at;

-- +goose Down
-- Existing rows with role tenant or owner cannot be stored in the old ENUM.
-- They are rewritten to user, which discards that role distinction.
UPDATE users SET role = 'user' WHERE role IN ('tenant', 'owner');

ALTER TABLE users
    MODIFY COLUMN role ENUM('admin', 'user') NOT NULL DEFAULT 'user';

ALTER TABLE users
    DROP COLUMN phone,
    DROP COLUMN is_active,
    DROP COLUMN last_login_at,
    DROP COLUMN deleted_at;
