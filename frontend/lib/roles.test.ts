import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { Permission, canAny, hasPermission } from "./permissions.ts";
import {
  canAccessOwnerNav,
  homeForPermissions,
  isSafeNextPath,
  ownerItemVisible,
  postLoginPath,
  resolveAuthRedirect,
  roleDisplayName,
  roleLabel,
} from "./roles.ts";

const all = Object.values(Permission);
const tenantPermissions = [
  Permission.AccountProfileUpdate,
  Permission.AccountPasswordChange,
  Permission.TenantPortalAccess,
  Permission.TenantContractRead,
  Permission.TenantBillsRead,
  Permission.TenantBillsSubmitSlip,
  Permission.TenantSlipsReadOwn,
];
const ownerPermissions = all.filter((code) => !code.startsWith("tenant.") && !code.startsWith("users.") && code !== Permission.RolesRead && code !== Permission.RolesManage && code !== Permission.DormScopeAll);
const adminPermissions = all.filter((code) => !code.startsWith("tenant."));
const userPermissions = [Permission.AccountProfileUpdate, Permission.AccountPasswordChange];

describe("hasPermission / canAny", () => {
  it("uses only the effective permission list and ignores unknown codes", () => {
    assert.equal(hasPermission({ permissions: [Permission.BillsRead] }, Permission.BillsRead), true);
    assert.equal(hasPermission({ permissions: ["unknown.permission"] }, "unknown.permission"), false);
    assert.equal(hasPermission({ permissions: [] }, ""), false);
    assert.equal(hasPermission(null, Permission.BillsRead), false);
    assert.equal(canAny({ permissions: [Permission.SlipsRead] }, [Permission.SlipsReview, Permission.SlipsRead]), true);
    assert.equal(canAny([], [Permission.UsersRead]), false);
  });

  it("does not infer permission from role labels", () => {
    const roleWithNoGrants = { roles: [{ key: "admin", name: "ผู้ดูแลระบบ" }], permissions: [] };
    assert.equal(hasPermission(roleWithNoGrants, Permission.UsersRead), false);
    assert.equal(homeForPermissions(roleWithNoGrants), "/waiting");
  });
});

describe("role display labels", () => {
  it("renders names for display only", () => {
    assert.equal(roleLabel("owner"), "เจ้าของหอ");
    assert.equal(roleLabel("tenant"), "ผู้เช่า");
    assert.equal(roleLabel("custom_abc"), "custom_abc");
    assert.equal(roleDisplayName({ roles: [{ key: "owner", name: "เจ้าของหอ" }, { key: "custom_x", name: "ผู้ตรวจสอบ" }] }), "เจ้าของหอ, ผู้ตรวจสอบ");
  });
});

describe("permission-based landing", () => {
  it("picks the first accessible portal without checking role names", () => {
    assert.equal(homeForPermissions({ permissions: adminPermissions }), "/admin");
    assert.equal(homeForPermissions({ permissions: ownerPermissions }), "/owner");
    assert.equal(homeForPermissions({ permissions: tenantPermissions }), "/");
    assert.equal(homeForPermissions({ permissions: userPermissions }), "/waiting");
    assert.equal(homeForPermissions(undefined), "/waiting");
    assert.equal(homeForPermissions({ permissions: [Permission.BillsRead] }), "/owner/billing");
    assert.equal(homeForPermissions({ permissions: [Permission.RolesRead] }), "/admin");
    assert.equal(homeForPermissions({ permissions: [] }), "/waiting");
  });

  it("filters owner navigation and actions by operation permission", () => {
    assert.equal(canAccessOwnerNav({ permissions: [Permission.BillsRead] }, "billing"), true);
    assert.equal(canAccessOwnerNav({ permissions: [Permission.BillsRead] }, "payments"), false);
    assert.equal(ownerItemVisible({ permissions: [Permission.BillsRead] }, "/owner"), true);
    assert.equal(ownerItemVisible({ permissions: [Permission.BillsRead] }, "/owner/rooms"), false);
    assert.equal(ownerItemVisible({ permissions: [...ownerPermissions] }, "/owner/rooms/1"), true);
  });
});

describe("resolveAuthRedirect", () => {
  it("sends anonymous visitors to login and keeps login/register open", () => {
    assert.deepEqual(resolveAuthRedirect({ pathname: "/login", isAuthenticated: false }), { type: "allow" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/", isAuthenticated: false }), { type: "redirect", href: "/login" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/owner/rooms", isAuthenticated: false }), { type: "redirect", href: "/login?next=%2Fowner%2Frooms" });
  });

  it("sends authenticated accounts away from public pages to their landing", () => {
    assert.deepEqual(resolveAuthRedirect({ pathname: "/login", isAuthenticated: true, permissions: tenantPermissions }), { type: "redirect", href: "/" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/register", isAuthenticated: true, permissions: ownerPermissions }), { type: "redirect", href: "/owner" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/waiting", isAuthenticated: true, permissions: ownerPermissions }), { type: "redirect", href: "/owner" });
  });

  it("always allows /me and waiting only while there is no portal", () => {
    for (const permissions of [userPermissions, tenantPermissions, ownerPermissions, adminPermissions]) {
      assert.deepEqual(resolveAuthRedirect({ pathname: "/me", isAuthenticated: true, permissions }), { type: "allow" });
    }
    assert.deepEqual(resolveAuthRedirect({ pathname: "/waiting", isAuthenticated: true, permissions: userPermissions }), { type: "allow" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/owner", isAuthenticated: true, permissions: [] }), { type: "redirect", href: "/waiting" });
  });

  it("restricts owner, tenant and admin areas by permissions", () => {
    assert.deepEqual(resolveAuthRedirect({ pathname: "/owner", isAuthenticated: true, permissions: tenantPermissions }), { type: "redirect", href: "/" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/", isAuthenticated: true, permissions: ownerPermissions }), { type: "redirect", href: "/owner" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/bills", isAuthenticated: true, permissions: userPermissions }), { type: "redirect", href: "/waiting" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/bills", isAuthenticated: true, permissions: tenantPermissions }), { type: "allow" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/owner/rooms", isAuthenticated: true, permissions: ownerPermissions }), { type: "allow" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/admin/roles", isAuthenticated: true, permissions: ownerPermissions }), { type: "redirect", href: "/owner" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/admin/roles", isAuthenticated: true, permissions: [Permission.RolesRead] }), { type: "allow" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/admin/users", isAuthenticated: true, permissions: [Permission.UsersRead] }), { type: "allow" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/admin/users", isAuthenticated: true, permissions: [Permission.RolesRead] }), { type: "redirect", href: "/admin" });
  });

  it("admin has no tenant-side pages and therefore is redirected away from them", () => {
    assert.equal(hasPermission(adminPermissions, Permission.TenantPortalAccess), false);
    assert.equal(hasPermission(adminPermissions, Permission.TenantBillsRead), false);
    assert.deepEqual(resolveAuthRedirect({ pathname: "/", isAuthenticated: true, permissions: adminPermissions }), { type: "redirect", href: "/admin" });
    assert.deepEqual(resolveAuthRedirect({ pathname: "/bills", isAuthenticated: true, permissions: adminPermissions }), { type: "redirect", href: "/admin" });
  });
});

describe("postLoginPath", () => {
  it("rejects open redirects and paths the permissions cannot visit", () => {
    const tenant = { permissions: tenantPermissions };
    const owner = { permissions: ownerPermissions };
    assert.equal(postLoginPath(tenant, "https://evil.example"), "/");
    assert.equal(postLoginPath(tenant, "//evil.example"), "/");
    assert.equal(postLoginPath(tenant, "/owner/rooms"), "/");
    assert.equal(postLoginPath(owner, "/owner/rooms"), "/owner/rooms");
    assert.equal(postLoginPath({ permissions: userPermissions }, undefined), "/waiting");
  });
});

describe("isSafeNextPath", () => {
  it("allows only internal relative paths", () => {
    assert.equal(isSafeNextPath("/me"), true);
    assert.equal(isSafeNextPath("//evil"), false);
    assert.equal(isSafeNextPath("https://x"), false);
  });
});
