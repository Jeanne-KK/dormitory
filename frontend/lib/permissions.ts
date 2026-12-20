// Stable permission codes mirrored from backend/internal/authz/catalog.go.
// Unknown codes are ignored; UI permission checks never infer rights from a role.
export const Permission = {
  AccountProfileUpdate: "account.profile.update",
  AccountPasswordChange: "account.password.change",
  TenantPortalAccess: "tenant.portal.access",
  TenantContractRead: "tenant.contract.read",
  TenantBillsRead: "tenant.bills.read",
  TenantBillsSubmitSlip: "tenant.bills.submit_slip",
  TenantSlipsReadOwn: "tenant.slips.read_own",
  DormRead: "dorm.read",
  DormCreate: "dorm.create",
  DormUpdate: "dorm.update",
  DormScopeAll: "dorm.scope_all",
  PropertiesRead: "properties.read",
  PropertiesManage: "properties.manage",
  ContractsRead: "contracts.read",
  ContractsManage: "contracts.manage",
  MetersRead: "meters.read",
  MetersManage: "meters.manage",
  BillsRead: "bills.read",
  BillsIssue: "bills.issue",
  SlipsRead: "slips.read",
  SlipsReview: "slips.review",
  UsersRead: "users.read",
  UsersCreate: "users.create",
  UsersUpdate: "users.update",
  UsersSetStatus: "users.set_status",
  UsersResetPassword: "users.reset_password",
  RolesRead: "roles.read",
  RolesManage: "roles.manage",
} as const;

export type PermissionCode = (typeof Permission)[keyof typeof Permission];
const knownPermissions = new Set<string>(Object.values(Permission));

export type PermissionHolder = {
  permissions?: readonly string[] | null;
};

export function hasPermission(holder: PermissionHolder | readonly string[] | null | undefined, code: string): boolean {
  if (!code || !knownPermissions.has(code)) {
    return false;
  }
  const permissions = Array.isArray(holder)
    ? holder
    : (holder as PermissionHolder | null | undefined)?.permissions;
  return Array.isArray(permissions) && permissions.includes(code);
}

export function canAny(holder: PermissionHolder | readonly string[] | null | undefined, codes: readonly string[]): boolean {
  return codes.some((code) => hasPermission(holder, code));
}
