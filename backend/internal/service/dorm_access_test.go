package service

import (
	"testing"

	"backend/internal/authz"
)

func TestDormScopeUsesExplicitPermissionAndOwnership(t *testing.T) {
	t.Parallel()
	const ownerID = 10

	scopeAdmin := authz.NewActor(99, true, []string{authz.SystemRoleAdmin}, []string{authz.DormScopeAll, authz.DormRead})
	if !authz.CanAccessDorm(scopeAdmin, ownerID) {
		t.Fatal("explicit all-dorm scope should access another owner's dorm")
	}

	owner := authz.NewActor(ownerID, true, []string{authz.SystemRoleOwner}, []string{authz.DormRead})
	if !authz.CanAccessDorm(owner, ownerID) {
		t.Fatal("owner should access their own dorm")
	}
	if authz.CanAccessDorm(owner, 11) {
		t.Fatal("owner must not access another owner's dorm")
	}

	// Merely being named an admin or carrying a role key is never enough:
	// the effective snapshot must contain the explicit scope permission.
	roleOnly := authz.NewActor(99, true, []string{authz.SystemRoleAdmin}, nil)
	if roleOnly.Can(authz.DormRead) || authz.CanAccessDorm(roleOnly, ownerID) {
		t.Fatal("role names must not grant permissions")
	}

	tenant := authz.NewActor(20, true, []string{authz.SystemRoleTenant}, authz.SystemRoleDefinitions()[1].Permissions)
	if tenant.Can(authz.DormRead) || authz.CanAccessDorm(tenant, ownerID) {
		t.Fatal("tenant permissions must not grant dorm management permission or scope")
	}

	if authz.CanAccessDorm(authz.NewActor(99, false, []string{authz.SystemRoleAdmin}, []string{authz.DormScopeAll}), ownerID) {
		t.Fatal("inactive actor should be denied even with scope permission")
	}
	if authz.CanAccessDorm(authz.Actor{}, ownerID) {
		t.Fatal("zero actor should be denied")
	}
}

func TestActorPermissionsExcludeUnknownAndInactive(t *testing.T) {
	t.Parallel()
	active := authz.NewActor(1, true, nil, []string{authz.DormRead})
	if !active.Can(authz.DormRead) {
		t.Fatal("active known permission should be held")
	}
	if active.Can("not.a.permission") || active.Can("") {
		t.Fatal("unknown permission must be denied")
	}
	inactive := authz.NewActor(1, false, nil, []string{authz.DormRead})
	if inactive.Can(authz.DormRead) {
		t.Fatal("inactive actor must hold no effective permissions")
	}
}
