-- +goose Up
--
-- ON DELETE RESTRICT is used on every foreign key so a parent row cannot
-- be removed while children still exist. That blocks accidental cascading
-- loss of contracts when a dorm, room, or linked user is deleted. MySQL
-- still creates indexes for these FKs automatically. Money fields are
-- integer satang.
-- UNIQUE(user_id) keeps at most one account binding per user; the column
-- stays NULL for walk-in tenants and MySQL allows multiple NULLs. Ending a
-- contract clears user_id in the service layer so the same account can be
-- linked to a future contract without violating the unique index.
-- room_id is intentionally NOT unique: ended contracts must not block a
-- new contract for the same room. The active-contract-per-room rule is
-- enforced in the service layer.

CREATE TABLE contracts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    dorm_id BIGINT UNSIGNED NOT NULL,
    room_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NULL,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(32) NOT NULL,
    national_id CHAR(13) NULL,
    emergency_name VARCHAR(255) NULL,
    emergency_phone VARCHAR(32) NULL,
    deposit INT UNSIGNED NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    status ENUM('active', 'ended') NOT NULL DEFAULT 'active',
    ended_at TIMESTAMP NULL,
    end_note VARCHAR(255) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT uq_contracts_user UNIQUE (user_id),
    CONSTRAINT fk_contracts_dorm FOREIGN KEY (dorm_id) REFERENCES dorms (id) ON DELETE RESTRICT,
    CONSTRAINT fk_contracts_room FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE RESTRICT,
    CONSTRAINT fk_contracts_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
-- Drops all contract rows. This cannot be undone.
DROP TABLE contracts;
