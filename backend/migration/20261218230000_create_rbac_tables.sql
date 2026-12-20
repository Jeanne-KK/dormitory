-- +goose Up
-- Expand-only migration: users.role and its values are left untouched so the
-- previous backend can be restored during rollout. The application reconciles
-- permissions and system-role grants idempotently at startup.
CREATE TABLE permissions (
    code VARCHAR(100) NOT NULL PRIMARY KEY,
    description VARCHAR(255) NOT NULL DEFAULT '',
    permission_group VARCHAR(100) NOT NULL DEFAULT '',
    status ENUM('active', 'deprecated') NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE roles (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    role_key VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL UNIQUE,
    description VARCHAR(255) NOT NULL DEFAULT '',
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE role_permissions (
    role_id BIGINT UNSIGNED NOT NULL,
    permission_code VARCHAR(100) NOT NULL,
    PRIMARY KEY (role_id, permission_code),
    KEY idx_role_permissions_role_id (role_id),
    CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE CASCADE,
    CONSTRAINT fk_role_permissions_permission FOREIGN KEY (permission_code) REFERENCES permissions (code) ON UPDATE CASCADE ON DELETE RESTRICT
);

CREATE TABLE user_roles (
    user_id BIGINT UNSIGNED NOT NULL,
    role_id BIGINT UNSIGNED NOT NULL,
    assigned_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id),
    KEY idx_user_roles_user_id (user_id),
    KEY idx_user_roles_role_id (role_id),
    CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE RESTRICT
);

INSERT INTO roles (role_key, name, description, is_system) VALUES
    ('user', 'ผู้ใช้', 'สิทธิ์พื้นฐานของทุกบัญชี', TRUE),
    ('tenant', 'ผู้เช่า', 'พอร์ทัลผู้เช่า จัดการโดยวงจรชีวิตสัญญา', TRUE),
    ('owner', 'เจ้าของหอ', 'จัดการเฉพาะหอพักที่เป็นเจ้าของ', TRUE),
    ('admin', 'ผู้ดูแลระบบ', 'จัดการผู้ใช้และสิทธิ์ทั้งหมด', TRUE);

-- Every account keeps the baseline role; the old primary role is added as an
-- additive role. Soft-deleted and inactive accounts are included deliberately.
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.role_key = 'user';

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.role_key = u.role
WHERE u.role IN ('tenant', 'owner', 'admin');

-- +goose Down
-- Before dropping RBAC tables, project the primary role back onto the legacy
-- column. Custom roles and secondary roles cannot be represented in the old
-- ENUM and are intentionally lost on downgrade.
UPDATE users u
JOIN (
    SELECT ur.user_id,
        CASE
            WHEN MAX(r.role_key = 'admin') = 1 THEN 'admin'
            WHEN MAX(r.role_key = 'owner') = 1 THEN 'owner'
            WHEN MAX(r.role_key = 'tenant') = 1 THEN 'tenant'
            ELSE 'user'
        END AS legacy_role
    FROM user_roles ur
    JOIN roles r ON r.id = ur.role_id
    GROUP BY ur.user_id
) projected ON projected.user_id = u.id
SET u.role = projected.legacy_role;

DROP TABLE user_roles;
DROP TABLE role_permissions;
DROP TABLE roles;
DROP TABLE permissions;
