package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	"backend/internal/authz"
	"backend/internal/model"
	"backend/internal/repository"
)

var (
	ErrRoleNotFound             = errors.New("role not found")
	ErrRoleNameTaken            = errors.New("role name is already in use")
	ErrSystemRoleImmutable      = errors.New("system roles cannot be edited or deleted")
	ErrInvalidRoleInput         = errors.New("invalid role input")
	ErrInvalidPermission        = errors.New("permission code is absent or deprecated")
	ErrReservedPermission       = errors.New("reserved permissions cannot be assigned to custom roles")
	ErrInvalidRoleAssignment    = errors.New("user and tenant roles are managed by the system")
	ErrRoleInUse                = errors.New("role is still assigned to users")
	ErrCannotChangeOwnRoles     = errors.New("cannot change your own roles")
	ErrLastPrivilegeHolder      = errors.New("at least one active user with roles.manage must remain")
	ErrManagedRole              = errors.New("managed role can only be changed by its domain workflow")
	ErrRolePermissionNotPresent = errors.New("role references a permission absent from the permissions table")
)

// RBACService owns role management and is also the production Access
// implementation used by authentication and domain services.
type RBACService struct {
	repo repository.RBACRepository
	tx   repository.TxManager
}

func NewRBACService(repo repository.RBACRepository, tx repository.TxManager) *RBACService {
	return &RBACService{repo: repo, tx: tx}
}

var _ authz.Access = (*RBACService)(nil)

// Actor resolves a fresh database snapshot and is called on every protected
// request. It does not read users.role or trust permissions embedded in tokens.
func (s *RBACService) Actor(ctx context.Context, userID uint) (*authz.Actor, error) {
	return s.repo.FindActor(ctx, userID)
}

// Reconcile synchronizes code-owned seed definitions into the permissions
// table. It is idempotent, marks removed codes deprecated without deleting
// rows/links, adds missing grants to built-in roles, and never touches custom
// roles' grants.
func (s *RBACService) Reconcile(ctx context.Context) error {
	return s.reconcile(ctx, authz.PermissionCatalog(), authz.SystemRoleDefinitions())
}

// reconcile takes definitions as parameters so tests can prove how a code
// removed from a future catalog is retired without exposing an admin API.
func (s *RBACService) reconcile(ctx context.Context, defs []authz.PermissionDefinition, systemRoles []authz.RoleDefinition) error {
	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		codes := make([]string, 0, len(defs))
		rows := make([]model.Permission, 0, len(defs))
		for _, def := range defs {
			codes = append(codes, def.Code)
			rows = append(rows, model.Permission{
				Code: def.Code, Description: def.Description, Group: def.Group, Status: authz.PermissionActive,
			})
		}
		if err := s.repo.UpsertPermissions(txCtx, rows); err != nil {
			return err
		}
		if err := s.repo.MarkPermissionsDeprecatedExcept(txCtx, codes); err != nil {
			return err
		}
		for _, def := range systemRoles {
			if err := s.repo.EnsureSystemRole(txCtx, model.Role{
				Key: def.Key, Name: def.Name, Description: def.Description, IsSystem: true,
			}); err != nil {
				return err
			}
			role, err := s.repo.FindRoleByKey(txCtx, def.Key)
			if err != nil {
				return err
			}
			if role == nil {
				return fmt.Errorf("system role %q missing after reconcile", def.Key)
			}
			if err := s.repo.EnsureRolePermissions(txCtx, role.ID, def.Permissions); err != nil {
				return err
			}
		}
		return nil
	})
}

// ValidateRoutePermissions is the startup fail-fast check. It must run after
// Reconcile and before the HTTP server starts serving.
func (s *RBACService) ValidateRoutePermissions(ctx context.Context, codes []string) error {
	permissions, err := s.repo.ListPermissions(ctx)
	if err != nil {
		return err
	}
	known := make(map[string]bool, len(permissions))
	for _, p := range permissions {
		if p.Status == authz.PermissionActive {
			known[p.Code] = true
		}
	}
	for _, code := range codes {
		if code == "" || !known[code] {
			return fmt.Errorf("route permission %q is absent or deprecated in permissions table", code)
		}
	}
	return nil
}

func (s *RBACService) ListPermissions(ctx context.Context) ([]model.Permission, error) {
	actor, ok := authz.ActorFromContext(ctx)
	if !ok || !actor.Can(authz.RolesRead) {
		return nil, authz.ErrForbidden
	}
	all, err := s.repo.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.Permission, 0, len(all))
	for _, p := range all {
		if p.Status == authz.PermissionActive {
			out = append(out, p)
		}
	}
	return out, nil
}

// RoleNameMap supplies display labels for auth/user responses. Missing keys
// fall back to the stable key in the DTO layer.
func (s *RBACService) RoleNameMap(ctx context.Context) (map[string]string, error) {
	roles, err := s.repo.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(roles))
	for _, role := range roles {
		out[role.Key] = role.Name
	}
	return out, nil
}

func (s *RBACService) ListRoles(ctx context.Context) ([]model.RoleView, error) {
	actor, ok := authz.ActorFromContext(ctx)
	if !ok || !actor.Can(authz.RolesRead) {
		return nil, authz.ErrForbidden
	}
	roles, err := s.repo.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	return s.roleViews(ctx, roles)
}

func (s *RBACService) roleViews(ctx context.Context, roles []model.Role) ([]model.RoleView, error) {
	ids := make([]uint, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, role.ID)
	}
	perms, err := s.repo.RolePermissions(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]model.RoleView, 0, len(roles))
	for _, role := range roles {
		codes := perms[role.ID]
		if codes == nil {
			codes = []string{}
		}
		out = append(out, model.RoleView{
			ID: role.ID, Key: role.Key, Name: role.Name, Description: role.Description,
			IsSystem: role.IsSystem, Editable: !role.IsSystem,
			Assignable: !authz.IsManagedRole(role.Key), Permissions: codes,
		})
	}
	return out, nil
}

type RoleInput struct {
	Name        *string
	Description *string
	Permissions *[]string
}

type CreateRoleInput struct {
	Name        string
	Description string
	Permissions []string
}

func (s *RBACService) CreateRole(ctx context.Context, in CreateRoleInput) (*model.RoleView, error) {
	actor, ok := authz.ActorFromContext(ctx)
	actorID := uint(0)
	if ok {
		actorID = actor.UserID
	}
	var created *model.Role
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		fresh, err := s.lockActor(txCtx)
		if err != nil {
			return err
		}
		name, description, err := normalizeRoleFields(in.Name, in.Description)
		if err != nil {
			return err
		}
		codes, err := s.validateCustomPermissions(txCtx, fresh, in.Permissions)
		if err != nil {
			return err
		}
		existing, err := s.repo.FindRoleByName(txCtx, name)
		if err != nil {
			return err
		}
		if existing != nil {
			return ErrRoleNameTaken
		}
		key, err := newCustomRoleKey()
		if err != nil {
			return err
		}
		role := &model.Role{Key: key, Name: name, Description: description, IsSystem: false}
		if err := s.repo.CreateRole(txCtx, role); err != nil {
			if isDuplicateKey(err) {
				return ErrRoleNameTaken
			}
			return err
		}
		if err := s.repo.ReplaceRolePermissions(txCtx, role.ID, codes); err != nil {
			return err
		}
		created = role
		return nil
	})
	if err != nil {
		s.audit("role.create", actorID, 0, "denied", err.Error())
		return nil, err
	}
	s.audit("role.create", actorID, created.ID, "success", created.Key)
	views, err := s.roleViews(ctx, []model.Role{*created})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (s *RBACService) UpdateRole(ctx context.Context, roleID uint, in RoleInput) (*model.RoleView, error) {
	actor, _ := authz.ActorFromContext(ctx)
	var updated *model.Role
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		fresh, err := s.lockActor(txCtx)
		if err != nil {
			return err
		}
		role, err := s.repo.FindRoleByID(txCtx, roleID)
		if err != nil {
			return err
		}
		if role == nil {
			return ErrRoleNotFound
		}
		if role.IsSystem || authz.IsSystemRole(role.Key) {
			return ErrSystemRoleImmutable
		}
		name, description := role.Name, role.Description
		if in.Name != nil || in.Description != nil {
			n, d, err := normalizeRoleFields(stringValue(in.Name, role.Name), stringValue(in.Description, role.Description))
			if err != nil {
				return err
			}
			name, description = n, d
		}
		if name != role.Name {
			other, err := s.repo.FindRoleByName(txCtx, name)
			if err != nil {
				return err
			}
			if other != nil && other.ID != role.ID {
				return ErrRoleNameTaken
			}
		}
		var codes []string
		if in.Permissions != nil {
			codes, err = s.validateCustomPermissions(txCtx, fresh, *in.Permissions)
			if err != nil {
				return err
			}
		}
		role.Name, role.Description = name, description
		if err := s.repo.UpdateRole(txCtx, role); err != nil {
			if isDuplicateKey(err) {
				return ErrRoleNameTaken
			}
			return err
		}
		if in.Permissions != nil {
			if err := s.repo.ReplaceRolePermissions(txCtx, role.ID, codes); err != nil {
				return err
			}
		}
		updated = role
		return nil
	})
	if err != nil {
		s.audit("role.update", actor.UserID, roleID, "denied", err.Error())
		return nil, err
	}
	s.audit("role.update", actor.UserID, roleID, "success", updated.Key)
	views, err := s.roleViews(ctx, []model.Role{*updated})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (s *RBACService) DeleteRole(ctx context.Context, roleID uint) error {
	actor, _ := authz.ActorFromContext(ctx)
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.lockActor(txCtx); err != nil {
			return err
		}
		role, err := s.repo.FindRoleByID(txCtx, roleID)
		if err != nil {
			return err
		}
		if role == nil {
			return ErrRoleNotFound
		}
		if role.IsSystem || authz.IsSystemRole(role.Key) {
			return ErrSystemRoleImmutable
		}
		count, err := s.repo.CountRoleAssignments(txCtx, role.ID)
		if err != nil {
			return err
		}
		if count > 0 {
			return ErrRoleInUse
		}
		return s.repo.DeleteRole(txCtx, role.ID)
	})
	if err != nil {
		s.audit("role.delete", actor.UserID, roleID, "denied", err.Error())
		return err
	}
	s.audit("role.delete", actor.UserID, roleID, "success", "")
	return nil
}

// AssignRoles replaces only assignable roles. The baseline user role and any
// lifecycle-managed tenant role are preserved. The full permission, scope,
// reserved-code and last-manager checks execute in this same transaction.
func (s *RBACService) AssignRoles(ctx context.Context, actorID, targetID uint, roleIDs []uint) error {
	if roleIDs == nil {
		return ErrInvalidRoleAssignment
	}
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.repo.LockActiveUsers(txCtx); err != nil {
			return err
		}
		actor, err := s.repo.FindActor(txCtx, actorID)
		if err != nil {
			return err
		}
		if actor == nil || !actor.Active || !actor.Can(authz.RolesManage) {
			return authz.ErrForbidden
		}
		if actorID == targetID {
			return ErrCannotChangeOwnRoles
		}
		if err := s.applyAssignments(txCtx, actor, targetID, roleIDs); err != nil {
			return err
		}
		// Re-read and re-check after writes as a final invariant guard.
		count, err := s.repo.CountActiveUsersWithPermission(txCtx, authz.RolesManage)
		if err != nil {
			return err
		}
		if count < 1 {
			return ErrLastPrivilegeHolder
		}
		return nil
	})
	if err != nil {
		s.audit("user.roles.assign", actorID, targetID, "denied", err.Error())
		return err
	}
	s.audit("user.roles.assign", actorID, targetID, "success", fmt.Sprintf("%v", roleIDs))
	return nil
}

func (s *RBACService) applyAssignments(ctx context.Context, actor *authz.Actor, targetID uint, roleIDs []uint) error {
	target, err := s.repo.FindActor(ctx, targetID)
	if err != nil {
		return err
	}
	if target == nil {
		return ErrUserNotFound
	}
	desired := make([]uint, 0, len(roleIDs))
	seen := make(map[uint]bool, len(roleIDs))
	for _, id := range roleIDs {
		if id == 0 {
			return ErrInvalidRoleAssignment
		}
		if !seen[id] {
			seen[id] = true
			desired = append(desired, id)
		}
	}
	roles := make([]model.Role, 0, len(desired))
	desiredIDs := make(map[uint]bool, len(desired))
	retainsManage := false
	for _, id := range desired {
		role, err := s.repo.FindRoleByID(ctx, id)
		if err != nil {
			return err
		}
		if role == nil || authz.IsManagedRole(role.Key) {
			return ErrInvalidRoleAssignment
		}
		roles = append(roles, *role)
		desiredIDs[role.ID] = true
	}
	permMap, err := s.repo.RolePermissions(ctx, desired)
	if err != nil {
		return err
	}
	for _, role := range roles {
		codes := permMap[role.ID]
		if !authz.IsSystemRole(role.Key) {
			for _, code := range codes {
				if authz.IsReserved(code) {
					return authz.ErrPrivilegeEscalation
				}
			}
		}
		for _, code := range codes {
			if !actor.Can(code) {
				return authz.ErrPrivilegeEscalation
			}
			if code == authz.RolesManage {
				retainsManage = true
			}
		}
	}

	existing, err := s.repo.ListUserRoles(ctx, targetID)
	if err != nil {
		return err
	}
	existingByKey := make(map[string]model.Role, len(existing))
	for _, role := range existing {
		existingByKey[role.Key] = role
		if !authz.IsManagedRole(role.Key) && !desiredIDs[role.ID] {
			if err := s.repo.RemoveRole(ctx, targetID, role.ID); err != nil {
				return err
			}
		}
	}
	if _, ok := existingByKey[authz.SystemRoleUser]; !ok {
		baseline, err := s.repo.FindRoleByKey(ctx, authz.SystemRoleUser)
		if err != nil {
			return err
		}
		if baseline == nil {
			return ErrRolePermissionNotPresent
		}
		if err := s.repo.AssignRole(ctx, targetID, baseline.ID); err != nil {
			return err
		}
	}
	for _, role := range roles {
		if _, ok := existingByKey[role.Key]; ok {
			continue
		}
		if err := s.repo.AssignRole(ctx, targetID, role.ID); err != nil {
			return err
		}
	}

	wasManager := target.Active && target.Can(authz.RolesManage)
	if wasManager && !retainsManage {
		count, err := s.repo.CountActiveUsersWithPermission(ctx, authz.RolesManage)
		if err != nil {
			return err
		}
		// The new assignment has already been written in this transaction, so
		// count no longer includes a removed target. At least one must remain.
		if count < 1 {
			return ErrLastPrivilegeHolder
		}
	}
	after, err := s.repo.ListUserRoles(ctx, targetID)
	if err != nil {
		return err
	}
	return s.syncMirror(ctx, targetID, after)
}

func (s *RBACService) lockActor(ctx context.Context) (*authz.Actor, error) {
	if _, err := s.repo.LockActiveUsers(ctx); err != nil {
		return nil, err
	}
	contextActor, ok := authz.ActorFromContext(ctx)
	if !ok || contextActor.UserID == 0 {
		return nil, authz.ErrForbidden
	}
	fresh, err := s.repo.FindActor(ctx, contextActor.UserID)
	if err != nil {
		return nil, err
	}
	if fresh == nil || !fresh.Active || !fresh.Can(authz.RolesManage) {
		return nil, authz.ErrForbidden
	}
	return fresh, nil
}

func (s *RBACService) validateCustomPermissions(ctx context.Context, actor *authz.Actor, requested []string) ([]string, error) {
	all, err := s.repo.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	active := make(map[string]bool, len(all))
	for _, p := range all {
		if p.Status == authz.PermissionActive {
			active[p.Code] = true
		}
	}
	unique := make(map[string]bool, len(requested))
	for _, code := range requested {
		key := strings.TrimSpace(code)
		if key == "" || !active[key] {
			return nil, ErrInvalidPermission
		}
		if authz.IsReserved(key) {
			return nil, ErrReservedPermission
		}
		if !actor.Can(key) {
			return nil, authz.ErrPrivilegeEscalation
		}
		unique[key] = true
	}
	out := make([]string, 0, len(unique))
	for code := range unique {
		out = append(out, code)
	}
	// Deterministic output makes role responses and audits stable.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}

// GrantRole is used only by domain workflows for managed roles. It assumes the
// caller supplies a transaction context when atomicity with domain data is
// required, which registration and contract creation/deactivation do.
func (s *RBACService) GrantRole(ctx context.Context, userID uint, roleKey string) error {
	if roleKey != authz.SystemRoleUser && roleKey != authz.SystemRoleTenant {
		return ErrManagedRole
	}
	role, err := s.repo.FindRoleByKey(ctx, roleKey)
	if err != nil {
		return err
	}
	if role == nil {
		return ErrRoleNotFound
	}
	if err := s.repo.AssignRole(ctx, userID, role.ID); err != nil {
		s.audit("role.grant."+roleKey, userID, userID, "denied", err.Error())
		return err
	}
	if err := s.syncMirrorForKey(ctx, userID); err != nil {
		s.audit("role.grant."+roleKey, userID, userID, "denied", err.Error())
		return err
	}
	s.audit("role.grant."+roleKey, userID, userID, "success", "domain-managed")
	return nil
}

func (s *RBACService) RevokeRole(ctx context.Context, userID uint, roleKey string) error {
	if roleKey != authz.SystemRoleTenant {
		return ErrManagedRole
	}
	role, err := s.repo.FindRoleByKey(ctx, roleKey)
	if err != nil {
		return err
	}
	if role == nil {
		return ErrRoleNotFound
	}
	if err := s.repo.RemoveRole(ctx, userID, role.ID); err != nil {
		s.audit("role.revoke."+roleKey, userID, userID, "denied", err.Error())
		return err
	}
	if err := s.syncMirrorForKey(ctx, userID); err != nil {
		s.audit("role.revoke."+roleKey, userID, userID, "denied", err.Error())
		return err
	}
	s.audit("role.revoke."+roleKey, userID, userID, "success", "domain-managed")
	return nil
}

func (s *RBACService) syncMirrorForKey(ctx context.Context, userID uint) error {
	roles, err := s.repo.ListUserRoles(ctx, userID)
	if err != nil {
		return err
	}
	return s.syncMirror(ctx, userID, roles)
}

func (s *RBACService) syncMirror(ctx context.Context, userID uint, roles []model.Role) error {
	keys := make([]string, 0, len(roles))
	for _, role := range roles {
		keys = append(keys, role.Key)
	}
	return s.repo.SyncLegacyRole(ctx, userID, authz.PrimaryLegacyRole(keys))
}

func (s *RBACService) RoleExists(ctx context.Context, roleKey string) (bool, error) {
	role, err := s.repo.FindRoleByKey(ctx, roleKey)
	if err != nil {
		return false, err
	}
	return role != nil, nil
}

func (s *RBACService) CountActiveWithPermission(ctx context.Context, permission string) (int64, error) {
	return s.repo.CountActiveUsersWithPermission(ctx, permission)
}

// CheckCanDeactivate must be called inside UserService's deactivation
// transaction. Locking all active user rows serializes concurrent removals.
func (s *RBACService) CheckCanDeactivate(ctx context.Context, targetID uint) error {
	if _, err := s.repo.LockActiveUsers(ctx); err != nil {
		return err
	}
	target, err := s.repo.FindActor(ctx, targetID)
	if err != nil {
		return err
	}
	if target == nil || !target.Active || !target.Can(authz.RolesManage) {
		return nil
	}
	count, err := s.repo.CountActiveUsersWithPermission(ctx, authz.RolesManage)
	if err != nil {
		return err
	}
	if count <= 1 {
		return ErrLastPrivilegeHolder
	}
	return nil
}

// GrantRoleWithAudit is intentionally not exposed; role lifecycle audit is
// emitted by callers where the domain action is known.
func (s *RBACService) audit(action string, actorID, targetID uint, result, detail string) {
	log.Printf("rbac audit action=%s actor=%d target=%d result=%s detail=%q", action, actorID, targetID, result, detail)
}

func normalizeRoleFields(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 100 {
		return "", "", ErrInvalidRoleInput
	}
	if utf8.RuneCountInString(description) > 255 {
		return "", "", ErrInvalidRoleInput
	}
	return name, description, nil
}

func stringValue(ptr *string, fallback string) string {
	if ptr == nil {
		return fallback
	}
	return *ptr
}

func newCustomRoleKey() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "custom_" + hex.EncodeToString(b), nil
}
