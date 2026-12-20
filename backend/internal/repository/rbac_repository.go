package repository

import (
	"context"
	"errors"
	"time"

	"backend/internal/authz"
	"backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RBACRepository is the persistence boundary for role-based authorization.
// Methods participate in the transaction carried by ctx when one exists.
type RBACRepository interface {
	FindActor(ctx context.Context, userID uint) (*authz.Actor, error)

	ListPermissions(ctx context.Context) ([]model.Permission, error)
	ListRoles(ctx context.Context) ([]model.Role, error)
	FindRoleByID(ctx context.Context, id uint) (*model.Role, error)
	FindRoleByKey(ctx context.Context, key string) (*model.Role, error)
	FindRoleByName(ctx context.Context, name string) (*model.Role, error)
	RolePermissions(ctx context.Context, roleIDs []uint) (map[uint][]string, error)
	CreateRole(ctx context.Context, role *model.Role) error
	UpdateRole(ctx context.Context, role *model.Role) error
	DeleteRole(ctx context.Context, id uint) error
	ReplaceRolePermissions(ctx context.Context, roleID uint, codes []string) error

	ListUserRoles(ctx context.Context, userID uint) ([]model.Role, error)
	AssignRole(ctx context.Context, userID, roleID uint) error
	RemoveRole(ctx context.Context, userID, roleID uint) error
	SyncLegacyRole(ctx context.Context, userID uint, legacyRole string) error
	LockActiveUsers(ctx context.Context) ([]uint, error)
	CountActiveUsersWithPermission(ctx context.Context, code string) (int64, error)
	CountRoleAssignments(ctx context.Context, roleID uint) (int64, error)

	UpsertPermissions(ctx context.Context, definitions []model.Permission) error
	MarkPermissionsDeprecatedExcept(ctx context.Context, codes []string) error
	EnsureSystemRole(ctx context.Context, definition model.Role) error
	EnsureRolePermissions(ctx context.Context, roleID uint, codes []string) error
}

type rbacRepo struct {
	db *gorm.DB
}

func NewRBACRepository(db *gorm.DB) RBACRepository {
	return &rbacRepo{db: db}
}

func (r *rbacRepo) FindActor(ctx context.Context, userID uint) (*authz.Actor, error) {
	var user struct {
		ID       uint
		IsActive bool
	}
	db := dbFrom(ctx, r.db)
	err := db.Table("users").Select("id, is_active").
		Where("id = ? AND deleted_at IS NULL", userID).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var roles []string
	if err := db.Table("user_roles AS ur").
		Joins("JOIN roles AS r ON r.id = ur.role_id").
		Where("ur.user_id = ?", userID).
		Order("r.role_key ASC").
		Pluck("r.role_key", &roles).Error; err != nil {
		return nil, err
	}

	// The permissions table is the runtime authority: only codes physically
	// present and active in that table can ever enter the snapshot.
	var codes []string
	if err := db.Table("user_roles AS ur").
		Joins("JOIN role_permissions AS rp ON rp.role_id = ur.role_id").
		Joins("JOIN permissions AS p ON p.code = rp.permission_code").
		Where("ur.user_id = ? AND p.status = ?", userID, authz.PermissionActive).
		Distinct("rp.permission_code").
		Pluck("rp.permission_code", &codes).Error; err != nil {
		return nil, err
	}
	actor := authz.NewActor(user.ID, user.IsActive, roles, codes)
	return &actor, nil
}

func (r *rbacRepo) ListPermissions(ctx context.Context) ([]model.Permission, error) {
	var out []model.Permission
	err := dbFrom(ctx, r.db).Order("permission_group ASC, code ASC").Find(&out).Error
	return out, err
}

func (r *rbacRepo) ListRoles(ctx context.Context) ([]model.Role, error) {
	var out []model.Role
	err := dbFrom(ctx, r.db).Order("is_system DESC, id ASC").Find(&out).Error
	return out, err
}

func (r *rbacRepo) FindRoleByID(ctx context.Context, id uint) (*model.Role, error) {
	return r.findRole(ctx, "id = ?", id)
}

func (r *rbacRepo) FindRoleByKey(ctx context.Context, key string) (*model.Role, error) {
	return r.findRole(ctx, "role_key = ?", key)
}

func (r *rbacRepo) FindRoleByName(ctx context.Context, name string) (*model.Role, error) {
	return r.findRole(ctx, "name = ?", name)
}

func (r *rbacRepo) findRole(ctx context.Context, query string, arg any) (*model.Role, error) {
	var role model.Role
	err := dbFrom(ctx, r.db).Where(query, arg).First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *rbacRepo) RolePermissions(ctx context.Context, roleIDs []uint) (map[uint][]string, error) {
	out := make(map[uint][]string, len(roleIDs))
	if len(roleIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		RoleID uint
		Code   string
	}
	err := dbFrom(ctx, r.db).Table("role_permissions AS rp").
		Joins("JOIN permissions AS p ON p.code = rp.permission_code").
		Select("rp.role_id, rp.permission_code AS code").
		Where("rp.role_id IN ? AND p.status = ?", roleIDs, authz.PermissionActive).
		Order("rp.role_id ASC, rp.permission_code ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.RoleID] = append(out[row.RoleID], row.Code)
	}
	return out, nil
}

func (r *rbacRepo) CreateRole(ctx context.Context, role *model.Role) error {
	return dbFrom(ctx, r.db).Create(role).Error
}

func (r *rbacRepo) UpdateRole(ctx context.Context, role *model.Role) error {
	return dbFrom(ctx, r.db).Model(&model.Role{}).Where("id = ?", role.ID).
		Updates(map[string]any{"name": role.Name, "description": role.Description}).Error
}

func (r *rbacRepo) DeleteRole(ctx context.Context, id uint) error {
	return dbFrom(ctx, r.db).Where("id = ?", id).Delete(&model.Role{}).Error
}

func (r *rbacRepo) ReplaceRolePermissions(ctx context.Context, roleID uint, codes []string) error {
	db := dbFrom(ctx, r.db)
	if err := db.Where("role_id = ?", roleID).Delete(&model.RolePermission{}).Error; err != nil {
		return err
	}
	if len(codes) == 0 {
		return nil
	}
	rows := make([]model.RolePermission, 0, len(codes))
	for _, code := range codes {
		rows = append(rows, model.RolePermission{RoleID: roleID, PermissionCode: code})
	}
	return db.Create(&rows).Error
}

func (r *rbacRepo) ListUserRoles(ctx context.Context, userID uint) ([]model.Role, error) {
	var out []model.Role
	err := dbFrom(ctx, r.db).Table("roles AS r").
		Joins("JOIN user_roles AS ur ON ur.role_id = r.id").
		Where("ur.user_id = ?", userID).
		Order("r.id ASC").
		Find(&out).Error
	return out, err
}

func (r *rbacRepo) AssignRole(ctx context.Context, userID, roleID uint) error {
	row := model.UserRole{UserID: userID, RoleID: roleID, AssignedAt: time.Now()}
	return dbFrom(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
}

func (r *rbacRepo) RemoveRole(ctx context.Context, userID, roleID uint) error {
	return dbFrom(ctx, r.db).Where("user_id = ? AND role_id = ?", userID, roleID).
		Delete(&model.UserRole{}).Error
}

func (r *rbacRepo) SyncLegacyRole(ctx context.Context, userID uint, legacyRole string) error {
	// Transitional compatibility mirror only. Authorization never reads it.
	return dbFrom(ctx, r.db).Table("users").Where("id = ?", userID).
		UpdateColumn("role", legacyRole).Error
}

func (r *rbacRepo) LockActiveUsers(ctx context.Context) ([]uint, error) {
	var ids []uint
	err := dbFrom(ctx, r.db).Model(&model.User{}).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("is_active = ? AND deleted_at IS NULL", true).
		Order("id ASC").Pluck("id", &ids).Error
	return ids, err
}

func (r *rbacRepo) CountActiveUsersWithPermission(ctx context.Context, code string) (int64, error) {
	var count int64
	err := dbFrom(ctx, r.db).Table("users AS u").
		Joins("JOIN user_roles AS ur ON ur.user_id = u.id").
		Joins("JOIN role_permissions AS rp ON rp.role_id = ur.role_id").
		Joins("JOIN permissions AS p ON p.code = rp.permission_code").
		Where("u.is_active = ? AND u.deleted_at IS NULL AND rp.permission_code = ? AND p.status = ?", true, code, authz.PermissionActive).
		Distinct("u.id").Count(&count).Error
	return count, err
}

func (r *rbacRepo) CountRoleAssignments(ctx context.Context, roleID uint) (int64, error) {
	var count int64
	err := dbFrom(ctx, r.db).Model(&model.UserRole{}).Where("role_id = ?", roleID).Count(&count).Error
	return count, err
}

func (r *rbacRepo) UpsertPermissions(ctx context.Context, definitions []model.Permission) error {
	if len(definitions) == 0 {
		return nil
	}
	now := time.Now()
	for i := range definitions {
		definitions[i].Status = authz.PermissionActive
		definitions[i].UpdatedAt = now
	}
	return dbFrom(ctx, r.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"description", "permission_group", "status", "updated_at"}),
	}).Create(&definitions).Error
}

func (r *rbacRepo) MarkPermissionsDeprecatedExcept(ctx context.Context, codes []string) error {
	q := dbFrom(ctx, r.db).Model(&model.Permission{}).Where("status <> ?", authz.PermissionDeprecated)
	if len(codes) > 0 {
		q = q.Where("code NOT IN ?", codes)
	}
	return q.Update("status", authz.PermissionDeprecated).Error
}

func (r *rbacRepo) EnsureSystemRole(ctx context.Context, definition model.Role) error {
	db := dbFrom(ctx, r.db)
	existing, err := r.FindRoleByKey(ctx, definition.Key)
	if err != nil {
		return err
	}
	if existing == nil {
		return db.Create(&definition).Error
	}
	// Built-in labels are code-owned. Never touch grants here; EnsureRolePermissions
	// adds missing ones and retains links for deprecated codes as inert history.
	return db.Model(&model.Role{}).Where("id = ?", existing.ID).
		Updates(map[string]any{
			"name":        definition.Name,
			"description": definition.Description,
			"is_system":   true,
		}).Error
}

func (r *rbacRepo) EnsureRolePermissions(ctx context.Context, roleID uint, codes []string) error {
	if len(codes) == 0 {
		return nil
	}
	rows := make([]model.RolePermission, 0, len(codes))
	for _, code := range codes {
		rows = append(rows, model.RolePermission{RoleID: roleID, PermissionCode: code})
	}
	return dbFrom(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
}

var _ RBACRepository = (*rbacRepo)(nil)
