-- +goose Up
--
-- ON DELETE RESTRICT is used on every foreign key so a parent row cannot
-- be removed while children still exist. That blocks accidental cascading
-- loss of rooms when a building is deleted, buildings when a dorm is
-- deleted, settings when a dorm is deleted, or a dorm when its owner
-- user is deleted. MySQL still creates indexes for these FKs automatically.
-- Money fields are integer satang. No extra secondary indexes are added.
-- UNIQUE(dorm_id, code) and UNIQUE(building_id, number) enforce identity rules.

CREATE TABLE dorms (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    short_name VARCHAR(64) NOT NULL,
    owner_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_dorms_owner FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE dorm_settings (
    dorm_id BIGINT UNSIGNED NOT NULL PRIMARY KEY,
    water_per_unit INT UNSIGNED NOT NULL,
    electric_per_unit INT UNSIGNED NOT NULL,
    common_fee INT UNSIGNED NOT NULL,
    late_fee_per_day INT UNSIGNED NOT NULL,
    promptpay_id VARCHAR(32) NOT NULL,
    promptpay_name VARCHAR(255) NOT NULL,
    notice_days INT UNSIGNED NOT NULL DEFAULT 30,
    contract_terms TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_dorm_settings_dorm FOREIGN KEY (dorm_id) REFERENCES dorms (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE buildings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    dorm_id BIGINT UNSIGNED NOT NULL,
    code VARCHAR(8) NOT NULL,
    label VARCHAR(64) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT uq_buildings_dorm_code UNIQUE (dorm_id, code),
    CONSTRAINT fk_buildings_dorm FOREIGN KEY (dorm_id) REFERENCES dorms (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE rooms (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    building_id BIGINT UNSIGNED NOT NULL,
    number VARCHAR(16) NOT NULL,
    floor TINYINT UNSIGNED NOT NULL,
    rent INT UNSIGNED NOT NULL,
    status ENUM('vacant', 'occupied', 'maintenance', 'reserved') NOT NULL DEFAULT 'vacant',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT uq_rooms_building_number UNIQUE (building_id, number),
    CONSTRAINT fk_rooms_building FOREIGN KEY (building_id) REFERENCES buildings (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
-- Drops all dorm, settings, building, and room rows. This cannot be undone.
DROP TABLE rooms;
DROP TABLE buildings;
DROP TABLE dorm_settings;
DROP TABLE dorms;
