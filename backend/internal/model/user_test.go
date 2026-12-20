package model

import "testing"

func TestIsValidRole(t *testing.T) {
	t.Parallel()

	valid := []string{RoleUser, RoleTenant, RoleOwner, RoleAdmin}
	for _, role := range valid {
		if !IsValidRole(role) {
			t.Fatalf("expected %q to be valid", role)
		}
	}

	for _, role := range []string{"", "system_admin", "staff", "ADMIN", "User"} {
		if IsValidRole(role) {
			t.Fatalf("expected %q to be invalid", role)
		}
	}
}

func TestHasRole(t *testing.T) {
	t.Parallel()

	admin := &User{Role: RoleAdmin}
	if !admin.HasRole(RoleAdmin) {
		t.Fatal("admin should have RoleAdmin")
	}
	if !admin.HasRole(RoleOwner, RoleAdmin) {
		t.Fatal("admin should match when listed among allowed roles")
	}
	if admin.HasRole(RoleOwner) {
		t.Fatal("admin should not have RoleOwner")
	}
	if admin.HasRole() {
		t.Fatal("HasRole with no arguments should be false")
	}

	var missing *User
	if missing.HasRole(RoleAdmin) {
		t.Fatal("nil user should not have a role")
	}
}
