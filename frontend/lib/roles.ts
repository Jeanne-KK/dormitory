import { Permission, canAny, hasPermission } from "./permissions.ts";

export const RoleUser = "user";
export const RoleTenant = "tenant";
export const RoleOwner = "owner";
export const RoleAdmin = "admin";

export type RoleSummary = {
  key: string;
  name: string;
};

export type AccessSubject = {
  permissions?: readonly string[] | null;
  roles?: readonly RoleSummary[] | null;
};

/** Display-only label. Authorization always uses permissions. */
export function roleLabel(role: string): string {
  switch (role) {
    case RoleUser:
      return "ผู้ใช้";
    case RoleTenant:
      return "ผู้เช่า";
    case RoleOwner:
      return "เจ้าของหอ";
    case RoleAdmin:
      return "ผู้ดูแลระบบ";
    default:
      return role;
  }
}

export function roleDisplayName(subject: AccessSubject | null | undefined): string {
  const names = subject?.roles?.map((role) => role.name || roleLabel(role.key)).filter(Boolean) ?? [];
  return names.length > 0 ? names.join(", ") : "ไม่มีบทบาท";
}

export type OwnerNavKey =
  | "overview"
  | "rooms"
  | "tenants"
  | "meters"
  | "billing"
  | "payments"
  | "announcements"
  | "reports"
  | "settings";

// Each key maps to the operation permission(s) needed to open that screen.
// Hiding an item is UX only; the backend remains authoritative.
export const ownerNavPermissions: Record<OwnerNavKey, readonly string[]> = {
  overview: [Permission.DormRead],
  rooms: [Permission.PropertiesRead],
  tenants: [Permission.ContractsRead],
  meters: [Permission.MetersRead],
  billing: [Permission.BillsRead],
  payments: [Permission.SlipsRead],
  announcements: [Permission.DormRead],
  reports: [Permission.BillsRead],
  settings: [Permission.DormRead],
};

export const ownerNavItems: readonly { key: OwnerNavKey; href: string; label: string }[] = [
  { key: "overview", href: "/owner", label: "ภาพรวม" },
  { key: "rooms", href: "/owner/rooms", label: "อาคารและห้อง" },
  { key: "tenants", href: "/owner/tenants", label: "สัญญาและผู้เช่า" },
  { key: "meters", href: "/owner/meters", label: "จดมิเตอร์" },
  { key: "billing", href: "/owner/billing", label: "ออกบิล" },
  { key: "payments", href: "/owner/payments", label: "ตรวจสลิป" },
  { key: "announcements", href: "/owner/announcements", label: "ประกาศ" },
  { key: "reports", href: "/owner/reports", label: "รายงาน" },
  { key: "settings", href: "/owner/settings", label: "ตั้งค่า" },
];

export function canAccessOwnerNav(subject: AccessSubject | null | undefined, key: OwnerNavKey): boolean {
  return canAny(subject, ownerNavPermissions[key]);
}

export function isPublicPath(pathname: string): boolean {
  return pathname === "/login" || pathname === "/register";
}

export function isOwnerPath(pathname: string): boolean {
  return pathname === "/owner" || pathname.startsWith("/owner/");
}

export function isAdminPath(pathname: string): boolean {
  return pathname === "/admin" || pathname.startsWith("/admin/");
}

export function isWaitingPath(pathname: string): boolean {
  return pathname === "/waiting" || pathname.startsWith("/waiting/");
}

export function isMePath(pathname: string): boolean {
  return pathname === "/me" || pathname.startsWith("/me/");
}

export function isTenantPath(pathname: string): boolean {
  if (
    isPublicPath(pathname) ||
    isOwnerPath(pathname) ||
    isAdminPath(pathname) ||
    isWaitingPath(pathname) ||
    isMePath(pathname)
  ) {
    return false;
  }
  return true;
}

export function isSafeNextPath(next: string): boolean {
  return next.startsWith("/") && !next.startsWith("//") && !next.startsWith("/\\");
}

function canOpenOwnerRoute(subject: AccessSubject | null | undefined, pathname: string): boolean {
  if (pathname === "/owner" || pathname === "/owner/more") {
    return ownerNavItems.some((item) => canAccessOwnerNav(subject, item.key));
  }
  if (pathname.startsWith("/owner/rooms")) return canAny(subject, [Permission.PropertiesRead]);
  if (pathname.startsWith("/owner/tenants")) return canAny(subject, [Permission.ContractsRead]);
  if (pathname.startsWith("/owner/meters")) return canAny(subject, [Permission.MetersRead]);
  if (pathname.startsWith("/owner/billing")) return canAny(subject, [Permission.BillsRead]);
  if (pathname.startsWith("/owner/payments")) return canAny(subject, [Permission.SlipsRead]);
  if (pathname.startsWith("/owner/reports")) return canAny(subject, [Permission.BillsRead]);
  if (pathname.startsWith("/owner/settings")) return canAny(subject, [Permission.DormRead]);
  if (pathname.startsWith("/owner/announcements")) return canAny(subject, [Permission.DormRead]);
  return false;
}

function canOpenAdminRoute(subject: AccessSubject | null | undefined, pathname: string): boolean {
  if (pathname === "/admin") return canAny(subject, [Permission.UsersRead, Permission.RolesRead]);
  if (pathname.startsWith("/admin/roles")) return canAny(subject, [Permission.RolesRead]);
  if (pathname.startsWith("/admin/users")) return canAny(subject, [Permission.UsersRead]);
  return false;
}

function canOpenRoute(subject: AccessSubject | null | undefined, pathname: string): boolean {
  if (isMePath(pathname)) return true;
  if (isWaitingPath(pathname)) return true;
  if (isPublicPath(pathname)) return true;
  if (isAdminPath(pathname)) return canOpenAdminRoute(subject, pathname);
  if (isOwnerPath(pathname)) return canOpenOwnerRoute(subject, pathname);
  if (isTenantPath(pathname)) return canAny(subject, [Permission.TenantPortalAccess]);
  return false;
}

/** Landing is the first portal the subject can actually use, in fixed priority. */
export function homeForPermissions(subject: AccessSubject | null | undefined): string {
  if (!subject || !Array.isArray(subject.permissions)) {
    return "/waiting";
  }
  if (canOpenAdminRoute(subject, "/admin")) return "/admin";
  const firstOwner = ownerNavItems.find((item) => canAccessOwnerNav(subject, item.key));
  if (firstOwner) return firstOwner.href;
  if (canAny(subject, [Permission.TenantPortalAccess])) return "/";
  return "/waiting";
}

export type AuthDecision = { type: "allow" } | { type: "redirect"; href: string };

export function resolveAuthRedirect(input: {
  pathname: string;
  isAuthenticated: boolean;
  permissions?: readonly string[] | null;
  roles?: readonly RoleSummary[] | null;
}): AuthDecision {
  const { pathname, isAuthenticated } = input;
  const subject: AccessSubject = { permissions: input.permissions, roles: input.roles };

  if (!isAuthenticated) {
    if (isPublicPath(pathname)) return { type: "allow" };
    const next = pathname && pathname !== "/" ? `?next=${encodeURIComponent(pathname)}` : "";
    return { type: "redirect", href: `/login${next}` };
  }

  const home = homeForPermissions(subject);
  if (isPublicPath(pathname)) return { type: "redirect", href: home };
  if (isWaitingPath(pathname)) {
    return home === "/waiting" ? { type: "allow" } : { type: "redirect", href: home };
  }
  if (canOpenRoute(subject, pathname)) return { type: "allow" };
  return { type: "redirect", href: home };
}

export function postLoginPath(
  subject: AccessSubject | null | undefined,
  next?: string | null,
): string {
  const home = homeForPermissions(subject);
  if (!next || !isSafeNextPath(next)) return home;
  const decision = resolveAuthRedirect({
    pathname: next,
    isAuthenticated: true,
    permissions: subject?.permissions,
    roles: subject?.roles,
  });
  return decision.type === "allow" ? next : home;
}

export function ownerItemVisible(subject: AccessSubject | null | undefined, pathname: string): boolean {
  return canOpenOwnerRoute(subject, pathname);
}

export function canAccessTenantPortal(subject: AccessSubject | null | undefined): boolean {
  return hasPermission(subject, Permission.TenantPortalAccess);
}
