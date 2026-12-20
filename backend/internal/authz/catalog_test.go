package authz

import (
	"strings"
	"testing"
)

func TestCatalogCodesAreUniqueAndConsolidated(t *testing.T) {
	seen := map[string]bool{}
	for _, def := range PermissionCatalog() {
		if def.Code == "" || def.Description == "" || def.Group == "" {
			t.Fatalf("incomplete definition: %+v", def)
		}
		if seen[def.Code] {
			t.Fatalf("duplicate permission code %q", def.Code)
		}
		seen[def.Code] = true
	}
	for _, retired := range []string{
		"dorm.settings.read", "dorm.settings.update",
		"buildings.read", "buildings.manage", "rooms.read", "rooms.manage",
		"users.activate", "users.deactivate",
	} {
		if seen[retired] {
			t.Fatalf("over-specific permission %q must not exist", retired)
		}
	}
	for _, merged := range []string{
		DormRead, DormUpdate, PropertiesRead, PropertiesManage, UsersSetStatus,
	} {
		if !seen[merged] {
			t.Fatalf("merged permission %q missing from catalog", merged)
		}
	}
}

func TestSystemRoleGrantsMatchApprovedMatrix(t *testing.T) {
	active := map[string]bool{}
	for _, def := range PermissionCatalog() {
		active[def.Code] = true
	}
	roles := map[string]map[string]bool{}
	for _, role := range SystemRoleDefinitions() {
		if roles[role.Key] != nil {
			t.Fatalf("duplicate role %q", role.Key)
		}
		roles[role.Key] = map[string]bool{}
		for _, code := range role.Permissions {
			if !active[code] {
				t.Fatalf("role %s grants unknown permission %q", role.Key, code)
			}
			roles[role.Key][code] = true
		}
	}
	for _, key := range []string{SystemRoleUser, SystemRoleTenant, SystemRoleOwner, SystemRoleAdmin} {
		if roles[key] == nil {
			t.Fatalf("missing system role %q", key)
		}
		for _, baseline := range []string{AccountProfileUpdate, AccountPasswordChange} {
			if !roles[key][baseline] {
				t.Fatalf("role %s is missing baseline permission %q", key, baseline)
			}
		}
	}
	for code := range active {
		isTenantCode := strings.HasPrefix(code, "tenant.")
		if !isTenantCode && !roles[SystemRoleAdmin][code] {
			t.Fatalf("admin should hold non-tenant permission %q", code)
		}
		if isTenantCode && (roles[SystemRoleAdmin][code] || roles[SystemRoleOwner][code]) {
			t.Fatalf("operator roles must not hold tenant permission %q", code)
		}
		if roles[SystemRoleTenant][code] && !isTenantCode && code != AccountProfileUpdate && code != AccountPasswordChange {
			t.Fatalf("tenant should not hold %q", code)
		}
	}
	for _, key := range []string{SystemRoleUser, SystemRoleTenant, SystemRoleOwner} {
		for _, reserved := range []string{DormScopeAll, RolesManage} {
			if roles[key][reserved] {
				t.Fatalf("only system admin may hold reserved permission %q, found on %s", reserved, key)
			}
		}
	}
	if !roles[SystemRoleAdmin][DormScopeAll] || !roles[SystemRoleAdmin][RolesManage] {
		t.Fatal("system admin must hold both reserved permissions")
	}
	if roles[SystemRoleOwner][DormScopeAll] || roles[SystemRoleOwner][BillsRead] == false || roles[SystemRoleOwner][SlipsReview] == false {
		t.Fatal("owner must have operational permissions without global scope")
	}
}

func TestReservedAndManagedPredicates(t *testing.T) {
	for _, code := range []string{DormScopeAll, RolesManage} {
		if !IsReserved(code) {
			t.Fatalf("%q must be reserved", code)
		}
	}
	for _, code := range []string{DormRead, RolesRead, BillsRead} {
		if IsReserved(code) {
			t.Fatalf("%q must not be reserved", code)
		}
	}
	if !IsManagedRole(SystemRoleUser) || !IsManagedRole(SystemRoleTenant) || IsManagedRole(SystemRoleOwner) || IsManagedRole("custom_auditor") {
		t.Fatal("managed role classification is wrong")
	}
	if PrimaryLegacyRole([]string{SystemRoleTenant, SystemRoleOwner, SystemRoleAdmin}) != SystemRoleAdmin ||
		PrimaryLegacyRole([]string{"custom_auditor"}) != SystemRoleUser ||
		PrimaryLegacyRole([]string{SystemRoleTenant}) != SystemRoleTenant {
		t.Fatal("legacy mirror precedence must be admin > owner > tenant > user")
	}
}

func TestDormOperatorRequiresOperatorPermissionNotTenantOrRoleName(t *testing.T) {
	tenant := NewActor(1, true, []string{SystemRoleTenant}, SystemRoleDefinitions()[1].Permissions)
	if IsDormOperator(tenant) {
		t.Fatal("tenant-only grants are not operator permissions")
	}
	nameOnly := NewActor(2, true, []string{SystemRoleOwner}, nil)
	if IsDormOperator(nameOnly) {
		t.Fatal("role name alone must not make an account an operator")
	}
	customAuditor := NewActor(3, true, []string{"custom_auditor"}, []string{BillsRead})
	if !IsDormOperator(customAuditor) {
		t.Fatal("an explicit operator permission makes the actor an operator")
	}
}
