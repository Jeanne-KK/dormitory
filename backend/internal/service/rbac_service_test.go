package service

import (
	"context"
	"errors"
	"sort"
	"testing"

	"backend/internal/authz"
	"backend/internal/model"
)

// memoryRBAC is an in-memory RBACRepository used to test service transactions,
// reconciliation, escalation rules and effective-permission joins without a
// live MySQL server.
type memoryRBAC struct {
	permissions map[string]model.Permission
	roles       map[uint]model.Role
	rolePerms   map[uint]map[string]bool
	users       map[uint]*model.User
	userRoles   map[uint]map[uint]bool
	nextRoleID  uint
}

func newMemoryRBAC() *memoryRBAC {
	return &memoryRBAC{
		permissions: map[string]model.Permission{},
		roles:       map[uint]model.Role{},
		rolePerms:   map[uint]map[string]bool{},
		users:       map[uint]*model.User{},
		userRoles:   map[uint]map[uint]bool{},
	}
}

func (m *memoryRBAC) addUser(id uint, active bool) {
	m.users[id] = &model.User{ID: id, Name: "User", Email: "u@example.com", IsActive: active, Role: "user"}
}

func (m *memoryRBAC) roleID(key string) uint {
	for _, role := range m.roles {
		if role.Key == key {
			return role.ID
		}
	}
	return 0
}

func (m *memoryRBAC) give(userID uint, keys ...string) {
	if m.userRoles[userID] == nil {
		m.userRoles[userID] = map[uint]bool{}
	}
	for _, key := range keys {
		m.userRoles[userID][m.roleID(key)] = true
	}
}

func (m *memoryRBAC) addCustomRole(id uint, key, name string, codes ...string) {
	if id > m.nextRoleID {
		m.nextRoleID = id
	}
	m.roles[id] = model.Role{ID: id, Key: key, Name: name}
	m.rolePerms[id] = map[string]bool{}
	for _, code := range codes {
		m.rolePerms[id][code] = true
	}
}

func (m *memoryRBAC) FindActor(_ context.Context, userID uint) (*authz.Actor, error) {
	user := m.users[userID]
	if user == nil {
		return nil, nil
	}
	var keys []string
	effective := map[string]bool{}
	for roleID := range m.userRoles[userID] {
		role, ok := m.roles[roleID]
		if !ok {
			continue
		}
		keys = append(keys, role.Key)
		for code := range m.rolePerms[roleID] {
			if p, exists := m.permissions[code]; exists && p.Status == authz.PermissionActive {
				effective[code] = true
			}
		}
	}
	codes := make([]string, 0, len(effective))
	for code := range effective {
		codes = append(codes, code)
	}
	actor := authz.NewActor(user.ID, user.IsActive, keys, codes)
	return &actor, nil
}

func (m *memoryRBAC) ListPermissions(context.Context) ([]model.Permission, error) {
	out := make([]model.Permission, 0, len(m.permissions))
	for _, p := range m.permissions {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}

func (m *memoryRBAC) ListRoles(context.Context) ([]model.Role, error) {
	ids := make([]int, 0, len(m.roles))
	for id := range m.roles {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	out := make([]model.Role, 0, len(ids))
	for _, id := range ids {
		out = append(out, m.roles[uint(id)])
	}
	return out, nil
}

func (m *memoryRBAC) FindRoleByID(_ context.Context, id uint) (*model.Role, error) {
	role, ok := m.roles[id]
	if !ok {
		return nil, nil
	}
	cp := role
	return &cp, nil
}

func (m *memoryRBAC) FindRoleByKey(_ context.Context, key string) (*model.Role, error) {
	id := m.roleID(key)
	if id == 0 {
		return nil, nil
	}
	return m.FindRoleByID(context.Background(), id)
}

func (m *memoryRBAC) FindRoleByName(_ context.Context, name string) (*model.Role, error) {
	for _, role := range m.roles {
		if role.Name == name {
			cp := role
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *memoryRBAC) RolePermissions(_ context.Context, roleIDs []uint) (map[uint][]string, error) {
	out := map[uint][]string{}
	for _, id := range roleIDs {
		codes := []string{}
		for code := range m.rolePerms[id] {
			if p, ok := m.permissions[code]; ok && p.Status == authz.PermissionActive {
				codes = append(codes, code)
			}
		}
		sort.Strings(codes)
		out[id] = codes
	}
	return out, nil
}

func (m *memoryRBAC) CreateRole(_ context.Context, role *model.Role) error {
	m.nextRoleID++
	role.ID = m.nextRoleID
	m.roles[role.ID] = *role
	m.rolePerms[role.ID] = map[string]bool{}
	return nil
}

func (m *memoryRBAC) UpdateRole(_ context.Context, role *model.Role) error {
	current := m.roles[role.ID]
	current.Name, current.Description = role.Name, role.Description
	m.roles[role.ID] = current
	return nil
}

func (m *memoryRBAC) DeleteRole(_ context.Context, id uint) error {
	delete(m.roles, id)
	delete(m.rolePerms, id)
	return nil
}

func (m *memoryRBAC) ReplaceRolePermissions(_ context.Context, roleID uint, codes []string) error {
	m.rolePerms[roleID] = map[string]bool{}
	for _, code := range codes {
		m.rolePerms[roleID][code] = true
	}
	return nil
}

func (m *memoryRBAC) ListUserRoles(_ context.Context, userID uint) ([]model.Role, error) {
	var out []model.Role
	for id := range m.userRoles[userID] {
		if role, ok := m.roles[id]; ok {
			out = append(out, role)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (m *memoryRBAC) AssignRole(_ context.Context, userID, roleID uint) error {
	if m.userRoles[userID] == nil {
		m.userRoles[userID] = map[uint]bool{}
	}
	m.userRoles[userID][roleID] = true
	return nil
}

func (m *memoryRBAC) RemoveRole(_ context.Context, userID, roleID uint) error {
	delete(m.userRoles[userID], roleID)
	return nil
}

func (m *memoryRBAC) SyncLegacyRole(_ context.Context, userID uint, legacy string) error {
	if user := m.users[userID]; user != nil {
		user.Role = legacy
	}
	return nil
}

func (m *memoryRBAC) LockActiveUsers(context.Context) ([]uint, error) {
	var ids []uint
	for id, user := range m.users {
		if user.IsActive {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

func (m *memoryRBAC) CountActiveUsersWithPermission(ctx context.Context, code string) (int64, error) {
	var count int64
	for id := range m.users {
		actor, _ := m.FindActor(ctx, id)
		if actor != nil && actor.Can(code) {
			count++
		}
	}
	return count, nil
}

func (m *memoryRBAC) CountRoleAssignments(_ context.Context, roleID uint) (int64, error) {
	var count int64
	for _, roles := range m.userRoles {
		if roles[roleID] {
			count++
		}
	}
	return count, nil
}

func (m *memoryRBAC) UpsertPermissions(_ context.Context, definitions []model.Permission) error {
	for _, def := range definitions {
		old, exists := m.permissions[def.Code]
		if exists {
			def.CreatedAt = old.CreatedAt
		}
		m.permissions[def.Code] = def
	}
	return nil
}

func (m *memoryRBAC) MarkPermissionsDeprecatedExcept(_ context.Context, codes []string) error {
	present := map[string]bool{}
	for _, code := range codes {
		present[code] = true
	}
	for code, p := range m.permissions {
		if !present[code] {
			p.Status = authz.PermissionDeprecated
			m.permissions[code] = p
		}
	}
	return nil
}

func (m *memoryRBAC) EnsureSystemRole(_ context.Context, definition model.Role) error {
	if existing, _ := m.FindRoleByKey(context.Background(), definition.Key); existing != nil {
		definition.ID = existing.ID
		m.roles[existing.ID] = definition
		return nil
	}
	m.nextRoleID++
	definition.ID = m.nextRoleID
	m.roles[definition.ID] = definition
	m.rolePerms[definition.ID] = map[string]bool{}
	return nil
}

func (m *memoryRBAC) EnsureRolePermissions(_ context.Context, roleID uint, codes []string) error {
	if m.rolePerms[roleID] == nil {
		m.rolePerms[roleID] = map[string]bool{}
	}
	for _, code := range codes {
		m.rolePerms[roleID][code] = true
	}
	return nil
}

func rbacFixture(t *testing.T) (*memoryRBAC, *RBACService, context.Context) {
	t.Helper()
	repo := newMemoryRBAC()
	svc := NewRBACService(repo, nopTx{})
	if err := svc.Reconcile(context.Background()); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	repo.addUser(1, true)
	repo.give(1, authz.SystemRoleUser, authz.SystemRoleAdmin)
	actor, err := svc.Actor(context.Background(), 1)
	if err != nil || actor == nil || !actor.Can(authz.RolesManage) {
		t.Fatalf("admin actor not ready: %+v %v", actor, err)
	}
	return repo, svc, authz.WithActor(context.Background(), *actor)
}

func TestReconcileIsIdempotentAddsNewGrantsAndKeepsCustomRoles(t *testing.T) {
	repo, svc, _ := rbacFixture(t)
	wantPermissions := len(authz.PermissionCatalog())
	wantRoles := len(authz.SystemRoleDefinitions())
	if len(repo.permissions) != wantPermissions || len(repo.roles) != wantRoles {
		t.Fatalf("seed counts: permissions=%d roles=%d", len(repo.permissions), len(repo.roles))
	}
	repo.addCustomRole(100, "custom_auditor", "ผู้ตรวจสอบ", authz.BillsRead, authz.DormRead)
	// Simulate upgrading a database that predates slips.review and lacks the
	// grants for it: reconcile must add both permission row and system grants.
	delete(repo.permissions, authz.SlipsReview)
	delete(repo.rolePerms[repo.roleID(authz.SystemRoleOwner)], authz.SlipsReview)
	delete(repo.rolePerms[repo.roleID(authz.SystemRoleAdmin)], authz.SlipsReview)
	if err := svc.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := svc.Reconcile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(repo.permissions) != wantPermissions || len(repo.roles) != wantRoles+1 {
		t.Fatalf("reconcile duplicated rows: permissions=%d roles=%d", len(repo.permissions), len(repo.roles))
	}
	for _, key := range []string{authz.SystemRoleOwner, authz.SystemRoleAdmin} {
		if !repo.rolePerms[repo.roleID(key)][authz.SlipsReview] {
			t.Fatalf("new permission was not granted to built-in role %s", key)
		}
	}
	if p := repo.permissions[authz.SlipsReview]; p.Status != authz.PermissionActive {
		t.Fatalf("reintroduced permission not active: %+v", p)
	}
	custom := repo.rolePerms[100]
	if len(custom) != 2 || !custom[authz.BillsRead] || !custom[authz.DormRead] || custom[authz.RolesManage] {
		t.Fatalf("reconcile overwrote custom role grants: %v", custom)
	}
}

func TestRemovedPermissionIsDeprecatedButLinkRetainedAndGrantsNothing(t *testing.T) {
	repo, svc, _ := rbacFixture(t)
	repo.addUser(2, true)
	repo.give(2, authz.SystemRoleUser, authz.SystemRoleOwner)
	full := authz.PermissionCatalog()
	var defs []authz.PermissionDefinition
	for _, def := range full {
		if def.Code != authz.SlipsReview {
			defs = append(defs, def)
		}
	}
	var roleDefs []authz.RoleDefinition
	for _, def := range authz.SystemRoleDefinitions() {
		var codes []string
		for _, code := range def.Permissions {
			if code != authz.SlipsReview {
				codes = append(codes, code)
			}
		}
		roleDefs = append(roleDefs, authz.RoleDefinition{Key: def.Key, Name: def.Name, Description: def.Description, Permissions: codes})
	}
	if err := svc.reconcile(context.Background(), defs, roleDefs); err != nil {
		t.Fatal(err)
	}
	if p := repo.permissions[authz.SlipsReview]; p.Status != authz.PermissionDeprecated {
		t.Fatalf("removed permission should be deprecated, got %q", p.Status)
	}
	if len(repo.permissions) != len(full) {
		t.Fatal("reconcile must not delete deprecated permission rows")
	}
	ownerID := repo.roleID(authz.SystemRoleOwner)
	if !repo.rolePerms[ownerID][authz.SlipsReview] {
		t.Fatal("reconcile must not delete existing role_permissions links")
	}
	owner, _ := svc.Actor(context.Background(), 2)
	if owner.Can(authz.SlipsReview) {
		t.Fatal("deprecated permission must not enter effective permissions")
	}
	if !owner.Can(authz.SlipsRead) {
		t.Fatal("other active grants should remain")
	}
	// Simulate a stale link whose permission row is absent. The inner join in
	// the production effective-permission query, and memoryRBAC here, ignore it.
	repo.addCustomRole(101, "custom_ghost", "Ghost", "ghost.code")
	repo.give(2, "custom_ghost")
	owner, _ = svc.Actor(context.Background(), 2)
	if owner.Can("ghost.code") {
		t.Fatal("a code without a valid permissions row/link must not grant anything")
	}
}

func TestValidateRoutePermissionsFailsForMissingOrDeprecated(t *testing.T) {
	repo, svc, _ := rbacFixture(t)
	var codes []string
	for _, def := range authz.PermissionCatalog() {
		codes = append(codes, def.Code)
	}
	if err := svc.ValidateRoutePermissions(context.Background(), codes); err != nil {
		t.Fatalf("valid catalog rejected: %v", err)
	}
	if err := svc.ValidateRoutePermissions(context.Background(), []string{authz.DormRead, "route.not.in.table"}); err == nil {
		t.Fatal("unknown route permission must fail validation")
	}
	delete(repo.permissions, authz.DormRead)
	if err := svc.ValidateRoutePermissions(context.Background(), []string{authz.DormRead}); err == nil {
		t.Fatal("absent route permission must fail validation")
	}
	repo.permissions[authz.DormRead] = model.Permission{Code: authz.DormRead, Status: authz.PermissionDeprecated}
	if err := svc.ValidateRoutePermissions(context.Background(), []string{authz.DormRead}); err == nil {
		t.Fatal("deprecated route permission must fail validation")
	}
}

func TestCustomRoleRejectsMissingDeprecatedAndReservedCodesWithoutPartialWrite(t *testing.T) {
	repo, svc, adminCtx := rbacFixture(t)
	before := len(repo.roles)
	if _, err := svc.CreateRole(adminCtx, CreateRoleInput{Name: "Nearly valid", Permissions: []string{authz.BillsRead, "not.in.table"}}); !errors.Is(err, ErrInvalidPermission) {
		t.Fatalf("absent code: %v", err)
	}
	setMemoryPermissionStatus(repo, authz.SlipsReview, authz.PermissionDeprecated)
	if _, err := svc.CreateRole(adminCtx, CreateRoleInput{Name: "Deprecated reader", Permissions: []string{authz.SlipsReview}}); !errors.Is(err, ErrInvalidPermission) {
		t.Fatalf("deprecated code: %v", err)
	}
	setMemoryPermissionStatus(repo, authz.SlipsReview, authz.PermissionActive)
	for _, reserved := range []string{authz.RolesManage, authz.DormScopeAll} {
		if _, err := svc.CreateRole(adminCtx, CreateRoleInput{Name: "Reserved " + reserved, Permissions: []string{reserved, authz.BillsRead}}); !errors.Is(err, ErrReservedPermission) {
			t.Fatalf("reserved %s: %v", reserved, err)
		}
	}
	if len(repo.roles) != before {
		t.Fatal("rejected role creation left a partial role row")
	}
	valid, err := svc.CreateRole(adminCtx, CreateRoleInput{Name: "ผู้ตรวจบิล", Description: "อ่านบิลเท่านั้น", Permissions: []string{authz.BillsRead, authz.BillsRead}})
	if err != nil {
		t.Fatalf("valid create: %v", err)
	}
	if len(valid.Permissions) != 1 || valid.Permissions[0] != authz.BillsRead || valid.Editable != true || valid.Assignable != true {
		t.Fatalf("created role view: %+v", valid)
	}
	if _, err := svc.UpdateRole(adminCtx, valid.ID, RoleInput{Name: ptr("เปลี่ยนชื่อ"), Permissions: &[]string{authz.RolesManage}}); !errors.Is(err, ErrReservedPermission) {
		t.Fatalf("update add reserved: %v", err)
	}
	after, _ := repo.FindRoleByID(context.Background(), valid.ID)
	if after.Name != "ผู้ตรวจบิล" || len(repo.rolePerms[valid.ID]) != 1 || !repo.rolePerms[valid.ID][authz.BillsRead] {
		t.Fatalf("rejected edit partially changed role: %+v grants=%v", after, repo.rolePerms[valid.ID])
	}
	if _, err := svc.UpdateRole(adminCtx, repo.roleID(authz.SystemRoleOwner), RoleInput{Name: ptr("Owned")}); !errors.Is(err, ErrSystemRoleImmutable) {
		t.Fatalf("system edit: %v", err)
	}
}

func TestCustomRoleCreateAndEditCannotGrantBeyondActorsOwnPermissions(t *testing.T) {
	repo, svc, _ := rbacFixture(t)
	// Defense-in-depth fixture: a future/custom holder with roles.manage but
	// only one operational permission. Reserved-code creation is still denied.
	repo.addCustomRole(200, "custom_limited_manager", "Limited manager", authz.RolesManage, authz.DormRead)
	repo.addUser(2, true)
	repo.give(2, authz.SystemRoleUser, "custom_limited_manager")
	actor, _ := svc.Actor(context.Background(), 2)
	if actor == nil || !actor.Can(authz.RolesManage) || actor.Can(authz.BillsRead) {
		t.Fatalf("fixture actor: %+v", actor)
	}
	ctx := authz.WithActor(context.Background(), *actor)
	beforeRoles := len(repo.roles)
	if _, err := svc.CreateRole(ctx, CreateRoleInput{Name: "Too powerful", Permissions: []string{authz.BillsRead}}); !errors.Is(err, authz.ErrPrivilegeEscalation) {
		t.Fatalf("create beyond own: %v", err)
	}
	if len(repo.roles) != beforeRoles {
		t.Fatal("failed escalation check left a created role")
	}
	own, err := svc.CreateRole(ctx, CreateRoleInput{Name: "Dorm reader", Permissions: []string{authz.DormRead}})
	if err != nil {
		t.Fatalf("grant own permission: %v", err)
	}
	if _, err := svc.UpdateRole(ctx, own.ID, RoleInput{Permissions: &[]string{authz.DormRead, authz.BillsRead}}); !errors.Is(err, authz.ErrPrivilegeEscalation) {
		t.Fatalf("edit beyond own: %v", err)
	}
	if grants := repo.rolePerms[own.ID]; len(grants) != 1 || !grants[authz.DormRead] {
		t.Fatalf("failed edit changed grants: %v", grants)
	}
}

func TestAssignRolesRejectsRoleWithPermissionsBeyondActor(t *testing.T) {
	repo, svc, _ := rbacFixture(t)
	repo.addUser(2, true)
	repo.give(2, authz.SystemRoleUser)
	repo.addCustomRole(201, "custom_limited_assigner", "Limited assigner", authz.RolesManage, authz.DormRead)
	repo.addCustomRole(202, "custom_bill_reader", "Bill reader", authz.BillsRead)
	repo.addCustomRole(203, "custom_dorm_reader", "Dorm reader", authz.DormRead)
	// Actor is a third synthetic user so the self-change rule is not what is
	// under test here.
	repo.addUser(3, true)
	repo.give(3, authz.SystemRoleUser, "custom_limited_assigner")
	actor, _ := svc.Actor(context.Background(), 3)
	ctx := authz.WithActor(context.Background(), *actor)
	for _, roleID := range []uint{repo.roleID(authz.SystemRoleAdmin), repo.roleID(authz.SystemRoleOwner), 202} {
		if err := svc.AssignRoles(ctx, 3, 2, []uint{roleID}); !errors.Is(err, authz.ErrPrivilegeEscalation) {
			t.Fatalf("assign role %d beyond own: %v", roleID, err)
		}
		if len(repo.userRoles[2]) != 1 || !repo.userRoles[2][repo.roleID(authz.SystemRoleUser)] {
			t.Fatalf("failed assignment changed target roles: %v", repo.userRoles[2])
		}
	}
	if err := svc.AssignRoles(ctx, 3, 2, []uint{203}); err != nil {
		t.Fatalf("assign subset: %v", err)
	}
	if !repo.userRoles[2][203] || !repo.userRoles[2][repo.roleID(authz.SystemRoleUser)] {
		t.Fatalf("subset assignment missing grants: %v", repo.userRoles[2])
	}
}

func TestAssignRolesRejectsUserAndTenantPayloadWith422Semantics(t *testing.T) {
	repo, svc, adminCtx := rbacFixture(t)
	repo.addUser(3, true)
	repo.give(3, authz.SystemRoleUser, authz.SystemRoleTenant, authz.SystemRoleOwner)
	userID := repo.roleID(authz.SystemRoleUser)
	tenantID := repo.roleID(authz.SystemRoleTenant)
	for _, payload := range [][]uint{{userID}, {tenantID}, {userID, tenantID, repo.roleID(authz.SystemRoleOwner)}, nil, {999999}} {
		if err := svc.AssignRoles(adminCtx, 1, 3, payload); !errors.Is(err, ErrInvalidRoleAssignment) {
			t.Fatalf("payload %v: %v", payload, err)
		}
	}
	if len(repo.userRoles[3]) != 3 || !repo.userRoles[3][repo.roleID(authz.SystemRoleOwner)] {
		t.Fatalf("rejected payload changed assignments: %v", repo.userRoles[3])
	}
	if err := svc.AssignRoles(adminCtx, 1, 1, []uint{repo.roleID(authz.SystemRoleOwner)}); !errors.Is(err, ErrCannotChangeOwnRoles) {
		t.Fatalf("self assignment: %v", err)
	}
}

func TestAssignRolesReplacesOnlyAssignableRolesAndPreservesManagedOnes(t *testing.T) {
	repo, svc, adminCtx := rbacFixture(t)
	repo.addUser(3, true)
	repo.give(3, authz.SystemRoleUser, authz.SystemRoleTenant)
	repo.addCustomRole(204, "custom_auditor", "Auditor", authz.BillsRead, authz.SlipsRead)
	ownerID := repo.roleID(authz.SystemRoleOwner)
	// Owner + custom are allowed even when the target is also a tenant; the
	// managed user and tenant roles must remain and mirrors use precedence.
	if err := svc.AssignRoles(adminCtx, 1, 3, []uint{ownerID, 204}); err != nil {
		t.Fatalf("assign owner+custom: %v", err)
	}
	if !repo.userRoles[3][ownerID] || !repo.userRoles[3][204] || !repo.userRoles[3][repo.roleID(authz.SystemRoleTenant)] || !repo.userRoles[3][repo.roleID(authz.SystemRoleUser)] {
		t.Fatalf("roles after assign: %v", repo.userRoles[3])
	}
	if repo.users[3].Role != "owner" {
		t.Fatalf("legacy mirror after assign: %q", repo.users[3].Role)
	}
	if err := svc.AssignRoles(adminCtx, 1, 3, []uint{}); err != nil {
		t.Fatalf("clear assignable roles: %v", err)
	}
	if len(repo.userRoles[3]) != 2 || !repo.userRoles[3][repo.roleID(authz.SystemRoleUser)] || !repo.userRoles[3][repo.roleID(authz.SystemRoleTenant)] {
		t.Fatalf("managed roles not preserved: %v", repo.userRoles[3])
	}
	if repo.users[3].Role != "tenant" {
		t.Fatalf("legacy mirror after clear: %q", repo.users[3].Role)
	}
}

func TestDeleteRoleAndLastPrivilegeHolderGuards(t *testing.T) {
	repo, svc, adminCtx := rbacFixture(t)
	auditor, err := svc.CreateRole(adminCtx, CreateRoleInput{Name: "Auditor", Permissions: []string{authz.BillsRead}})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteRole(adminCtx, auditor.ID); err != nil {
		t.Fatalf("delete unused: %v", err)
	}
	repo.addUser(3, true)
	repo.give(3, authz.SystemRoleUser, authz.SystemRoleOwner)
	repo.addCustomRole(205, "custom_in_use", "In use", authz.BillsRead)
	repo.give(3, "custom_in_use")
	if err := svc.DeleteRole(adminCtx, 205); !errors.Is(err, ErrRoleInUse) {
		t.Fatalf("delete assigned custom: %v", err)
	}
	if _, exists := repo.roles[205]; !exists {
		t.Fatal("assigned role was deleted")
	}
	if err := svc.DeleteRole(adminCtx, repo.roleID(authz.SystemRoleAdmin)); !errors.Is(err, ErrSystemRoleImmutable) {
		t.Fatalf("delete system role: %v", err)
	}
	// User 1 is the sole active holder of roles.manage.
	if err := svc.CheckCanDeactivate(context.Background(), 1); !errors.Is(err, ErrLastPrivilegeHolder) {
		t.Fatalf("sole manager deactivation: %v", err)
	}
	repo.addUser(4, true)
	repo.give(4, authz.SystemRoleUser, authz.SystemRoleAdmin)
	if err := svc.CheckCanDeactivate(context.Background(), 1); err != nil {
		t.Fatalf("deactivation with another manager: %v", err)
	}
	repo.users[4].IsActive = false
	if err := svc.CheckCanDeactivate(context.Background(), 1); !errors.Is(err, ErrLastPrivilegeHolder) {
		t.Fatalf("inactive other manager must not satisfy guard: %v", err)
	}
}

func setMemoryPermissionStatus(repo *memoryRBAC, code, status string) {
	p := repo.permissions[code]
	p.Status = status
	repo.permissions[code] = p
}

func ptr(s string) *string { return &s }
