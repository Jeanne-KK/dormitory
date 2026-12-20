package service

import (
	"context"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/repository"
)

// legacyTestAccess adapts the old in-memory single-role fixtures used by the
// existing business-logic tests. It lives only in _test.go; production
// authorization never reads model.User.Role.
type legacyTestAccess struct {
	users repository.UserRepository
}

func newLegacyTestAccess(users repository.UserRepository) authz.Access {
	return legacyTestAccess{users: users}
}

func (a legacyTestAccess) Actor(ctx context.Context, userID uint) (*authz.Actor, error) {
	user, err := a.users.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, err
	}
	roleKeys := []string{authz.SystemRoleUser}
	roleKey := authz.SystemRoleUser
	switch user.Role {
	case model.RoleTenant:
		roleKey = authz.SystemRoleTenant
		roleKeys = append(roleKeys, roleKey)
	case model.RoleOwner:
		roleKey = authz.SystemRoleOwner
		roleKeys = append(roleKeys, roleKey)
	case model.RoleAdmin:
		roleKey = authz.SystemRoleAdmin
		roleKeys = append(roleKeys, roleKey)
	}
	var permissions []string
	for _, def := range authz.SystemRoleDefinitions() {
		if def.Key == authz.SystemRoleUser || def.Key == roleKey {
			permissions = append(permissions, def.Permissions...)
		}
	}
	actor := authz.NewActor(user.ID, user.IsActive, roleKeys, permissions)
	return &actor, nil
}

func (a legacyTestAccess) GrantRole(ctx context.Context, userID uint, roleKey string) error {
	if roleKey == authz.SystemRoleUser {
		return nil
	}
	user, err := a.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	switch roleKey {
	case authz.SystemRoleTenant:
		if user.Role == model.RoleUser {
			user.Role = model.RoleTenant
			return a.users.Save(ctx, user)
		}
		return nil
	default:
		return ErrManagedRole
	}
}

func (a legacyTestAccess) RevokeRole(ctx context.Context, userID uint, roleKey string) error {
	if roleKey != authz.SystemRoleTenant {
		return ErrManagedRole
	}
	user, err := a.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil || user.Role != model.RoleTenant {
		return nil
	}
	user.Role = model.RoleUser
	return a.users.Save(ctx, user)
}

func (a legacyTestAccess) RoleExists(ctx context.Context, roleKey string) (bool, error) {
	if authz.IsSystemRole(roleKey) {
		return true, nil
	}
	// Synthetic custom role keys enable role-filter tests without a database.
	return roleKey == "auditor", nil
}

func (a legacyTestAccess) CountActiveWithPermission(ctx context.Context, permission string) (int64, error) {
	users, _, err := a.users.List(ctx, repository.UserListFilter{})
	if err != nil {
		return 0, err
	}
	var count int64
	for i := range users {
		actor, err := a.Actor(ctx, users[i].ID)
		if err != nil {
			return 0, err
		}
		if actor != nil && actor.Can(permission) {
			count++
		}
	}
	return count, nil
}

func (a legacyTestAccess) CheckCanDeactivate(ctx context.Context, targetID uint) error {
	actor, err := a.Actor(ctx, targetID)
	if err != nil {
		return err
	}
	if actor == nil || !actor.Active || !actor.Can(authz.RolesManage) {
		return nil
	}
	// User-service fixtures configure the explicit-list fake as their
	// manager count; one manager must remain active.
	count, err := a.CountActiveWithPermission(ctx, authz.RolesManage)
	if err != nil {
		return err
	}
	if count <= 1 {
		return ErrLastPrivilegeHolder
	}
	return nil
}
