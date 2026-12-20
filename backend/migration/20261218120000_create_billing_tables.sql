-- +goose Up
--
-- Billing domain: meter readings -> bills -> payment slips.
-- ON DELETE RESTRICT is used on every foreign key so a parent row cannot
-- be removed while children still exist. That blocks accidental cascading
-- loss of readings, bills, or slips when a dorm, room, contract, bill, or
-- linked user is deleted. MySQL still creates indexes for these FKs
-- automatically; no extra secondary indexes are added.
-- Money fields (rent, *_fee, total) are integer satang, meter values are
-- plain INT UNSIGNED units. period is CHAR(7) 'YYYY-MM' so lexicographic
-- order equals chronological order.
-- UNIQUE(room_id, period) appears on both meter_readings and bills: one
-- reading per room per period, and one bill per room per period. The
-- service layer still pre-checks duplicates and tolerates MySQL 1062 on
-- insert, so a concurrent request maps onto a skip, not an error.
-- payment_slips keeps one row per submission: rejecting a slip never
-- rewrites it, the tenant simply uploads a new row (the latest row per
-- bill wins), so bill_id is intentionally NOT unique.

CREATE TABLE meter_readings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    room_id BIGINT UNSIGNED NOT NULL,
    period CHAR(7) NOT NULL,
    water INT UNSIGNED NOT NULL,
    electric INT UNSIGNED NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT uq_meter_readings_room_period UNIQUE (room_id, period),
    CONSTRAINT fk_meter_readings_room FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE bills (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    dorm_id BIGINT UNSIGNED NOT NULL,
    room_id BIGINT UNSIGNED NOT NULL,
    contract_id BIGINT UNSIGNED NOT NULL,
    period CHAR(7) NOT NULL,
    due_date DATE NOT NULL,
    status ENUM('issued', 'pending_slip', 'paid') NOT NULL DEFAULT 'issued',
    rent INT UNSIGNED NOT NULL,
    water_fee INT UNSIGNED NOT NULL,
    electric_fee INT UNSIGNED NOT NULL,
    common_fee INT UNSIGNED NOT NULL,
    late_fee INT UNSIGNED NOT NULL DEFAULT 0,
    water_units INT UNSIGNED NOT NULL,
    electric_units INT UNSIGNED NOT NULL,
    total INT UNSIGNED NOT NULL,
    paid_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT uq_bills_room_period UNIQUE (room_id, period),
    CONSTRAINT fk_bills_dorm FOREIGN KEY (dorm_id) REFERENCES dorms (id) ON DELETE RESTRICT,
    CONSTRAINT fk_bills_room FOREIGN KEY (room_id) REFERENCES rooms (id) ON DELETE RESTRICT,
    CONSTRAINT fk_bills_contract FOREIGN KEY (contract_id) REFERENCES contracts (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payment_slips (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    bill_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NULL,
    file_path VARCHAR(255) NOT NULL,
    original_name VARCHAR(255) NOT NULL,
    transferred_at TIMESTAMP NULL,
    status ENUM('pending', 'approved', 'rejected') NOT NULL DEFAULT 'pending',
    reject_reason VARCHAR(255) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_payment_slips_bill FOREIGN KEY (bill_id) REFERENCES bills (id) ON DELETE RESTRICT,
    CONSTRAINT fk_payment_slips_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
-- Drops all slip, bill, and meter reading rows. This cannot be undone.
DROP TABLE payment_slips;
DROP TABLE bills;
DROP TABLE meter_readings;
