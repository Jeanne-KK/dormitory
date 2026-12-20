// Package authz contains the pure, HTTP- and database-independent RBAC policy
// types. The authoritative list of permissions at runtime is the permissions
// table; the catalog below is seed/reconcile input only.
package authz

import "sort"

const (
	AccountProfileUpdate  = "account.profile.update"
	AccountPasswordChange = "account.password.change"
	TenantPortalAccess    = "tenant.portal.access"
	TenantContractRead    = "tenant.contract.read"
	TenantBillsRead       = "tenant.bills.read"
	TenantBillsSubmitSlip = "tenant.bills.submit_slip"
	TenantSlipsReadOwn    = "tenant.slips.read_own"
	DormRead              = "dorm.read"
	DormCreate            = "dorm.create"
	DormUpdate            = "dorm.update"
	DormScopeAll          = "dorm.scope_all"
	PropertiesRead        = "properties.read"
	PropertiesManage      = "properties.manage"
	ContractsRead         = "contracts.read"
	ContractsManage       = "contracts.manage"
	MetersRead            = "meters.read"
	MetersManage          = "meters.manage"
	BillsRead             = "bills.read"
	BillsIssue            = "bills.issue"
	SlipsRead             = "slips.read"
	SlipsReview           = "slips.review"
	UsersRead             = "users.read"
	UsersCreate           = "users.create"
	UsersUpdate           = "users.update"
	UsersSetStatus        = "users.set_status"
	UsersResetPassword    = "users.reset_password"
	RolesRead             = "roles.read"
	RolesManage           = "roles.manage"

	SystemRoleUser   = "user"
	SystemRoleTenant = "tenant"
	SystemRoleOwner  = "owner"
	SystemRoleAdmin  = "admin"
)

const (
	PermissionActive     = "active"
	PermissionDeprecated = "deprecated"
)

// PermissionDefinition is one seed/reconcile entry.
type PermissionDefinition struct {
	Code        string
	Description string
	Group       string
}

// RoleDefinition describes an immutable built-in role. Descriptions are Thai
// because they are surfaced in the administration UI.
type RoleDefinition struct {
	Key         string
	Name        string
	Description string
	Permissions []string
}

// PermissionCatalog is the seed list. Do not use it directly to authorize.
func PermissionCatalog() []PermissionDefinition {
	return []PermissionDefinition{
		{AccountProfileUpdate, "แก้ไขชื่อและเบอร์โทรของตนเอง", "บัญชี"},
		{AccountPasswordChange, "เปลี่ยนรหัสผ่านของตนเอง", "บัญชี"},
		{TenantPortalAccess, "เข้าสู่พอร์ทัลผู้เช่า", "ผู้เช่า"},
		{TenantContractRead, "ดูสัญญาเช่าของตนเอง", "ผู้เช่า"},
		{TenantBillsRead, "ดูบิลของตนเอง", "ผู้เช่า"},
		{TenantBillsSubmitSlip, "ส่งหลักฐานชำระเงินสำหรับบิลของตนเอง", "ผู้เช่า"},
		{TenantSlipsReadOwn, "ดูไฟล์สลิปของบิลตนเอง", "ผู้เช่า"},
		{DormRead, "ดูหอพักและการตั้งค่าหอพัก", "หอพักและคุณสมบัติ"},
		{DormCreate, "สร้างหอพัก", "หอพักและคุณสมบัติ"},
		{DormUpdate, "แก้ไขข้อมูลและการตั้งค่าหอพัก", "หอพักและคุณสมบัติ"},
		{DormScopeAll, "เข้าถึงหอพักทุกแห่ง (สงวนสำหรับผู้ดูแลระบบ)", "ขอบเขตการเข้าถึง"},
		{PropertiesRead, "ดูอาคารและห้องพัก", "หอพักและคุณสมบัติ"},
		{PropertiesManage, "สร้าง แก้ไข และลบอาคารและห้องพัก", "หอพักและคุณสมบัติ"},
		{ContractsRead, "ดูสัญญาเช่า", "สัญญาและมิเตอร์"},
		{ContractsManage, "สร้าง แก้ไข และสิ้นสุดสัญญาเช่า", "สัญญาและมิเตอร์"},
		{MetersRead, "ดูสถานะมิเตอร์", "สัญญาและมิเตอร์"},
		{MetersManage, "บันทึกค่ามิเตอร์", "สัญญาและมิเตอร์"},
		{BillsRead, "ดูรายการบิลของหอพัก", "การเงิน"},
		{BillsIssue, "ออกบิล", "การเงิน"},
		{SlipsRead, "ดูรายการและไฟล์สลิปของหอพัก", "การเงิน"},
		{SlipsReview, "ตรวจและอนุมัติหรือปฏิเสธสลิป", "การเงิน"},
		{UsersRead, "ดูรายการและข้อมูลผู้ใช้", "ผู้ใช้และสิทธิ์"},
		{UsersCreate, "สร้างผู้ใช้", "ผู้ใช้และสิทธิ์"},
		{UsersUpdate, "แก้ไขข้อมูลส่วนตัวของผู้ใช้", "ผู้ใช้และสิทธิ์"},
		{UsersSetStatus, "เปิดหรือปิดใช้งานบัญชีผู้ใช้", "ผู้ใช้และสิทธิ์"},
		{UsersResetPassword, "รีเซ็ตรหัสผ่านผู้ใช้", "ผู้ใช้และสิทธิ์"},
		{RolesRead, "ดู role และรายการ permission", "ผู้ใช้และสิทธิ์"},
		{RolesManage, "จัดการ custom role และกำหนด role ให้ผู้ใช้ (สงวนสำหรับผู้ดูแลระบบ)", "ผู้ใช้และสิทธิ์"},
	}
}

// SystemRoleDefinitions is the immutable built-in set. Reconcile adds missing
// grants only; it never edits or deletes custom roles.
func SystemRoleDefinitions() []RoleDefinition {
	base := []string{AccountProfileUpdate, AccountPasswordChange}
	tenant := appendCopy(base,
		TenantPortalAccess, TenantContractRead, TenantBillsRead, TenantBillsSubmitSlip, TenantSlipsReadOwn,
	)
	owner := appendCopy(base,
		DormRead, DormCreate, DormUpdate, PropertiesRead, PropertiesManage,
		ContractsRead, ContractsManage, MetersRead, MetersManage,
		BillsRead, BillsIssue, SlipsRead, SlipsReview,
	)
	admin := appendCopy(owner,
		UsersRead, UsersCreate, UsersUpdate, UsersSetStatus, UsersResetPassword,
		RolesRead, RolesManage, DormScopeAll,
	)
	return []RoleDefinition{
		{Key: SystemRoleUser, Name: "ผู้ใช้", Description: "สิทธิ์พื้นฐานของทุกบัญชี", Permissions: base},
		{Key: SystemRoleTenant, Name: "ผู้เช่า", Description: "พอร์ทัลผู้เช่า จัดการโดยวงจรชีวิตสัญญา", Permissions: tenant},
		{Key: SystemRoleOwner, Name: "เจ้าของหอ", Description: "จัดการเฉพาะหอพักที่เป็นเจ้าของ", Permissions: owner},
		{Key: SystemRoleAdmin, Name: "ผู้ดูแลระบบ", Description: "จัดการผู้ใช้และสิทธิ์ทั้งหมด", Permissions: admin},
	}
}

func appendCopy(base []string, extra ...string) []string {
	out := make([]string, 0, len(base)+len(extra))
	out = append(out, base...)
	out = append(out, extra...)
	return out
}

// IsReserved reports whether code may only belong to the built-in admin role.
func IsReserved(code string) bool {
	return code == DormScopeAll || code == RolesManage
}

// IsSystemRole reports whether key identifies an immutable built-in role.
func IsSystemRole(key string) bool {
	switch key {
	case SystemRoleUser, SystemRoleTenant, SystemRoleOwner, SystemRoleAdmin:
		return true
	default:
		return false
	}
}

// IsManagedRole reports roles whose assignment is owned by a domain workflow.
func IsManagedRole(key string) bool {
	return key == SystemRoleUser || key == SystemRoleTenant
}

// IsDormOperator reports whether an actor holds any operator-side dorm
// capability. Tenant-only permissions do not make an account an operator.
func IsDormOperator(a Actor) bool {
	for _, code := range []string{
		DormRead, DormCreate, DormUpdate, PropertiesRead, PropertiesManage,
		ContractsRead, ContractsManage, MetersRead, MetersManage,
		BillsRead, BillsIssue, SlipsRead, SlipsReview, DormScopeAll,
	} {
		if a.Can(code) {
			return true
		}
	}
	return false
}

// PrimaryLegacyRole derives the transitional users.role mirror and deprecated
// API field from role keys. It is never used for authorization.
func PrimaryLegacyRole(roleKeys []string) string {
	have := make(map[string]bool, len(roleKeys))
	for _, key := range roleKeys {
		have[key] = true
	}
	for _, key := range []string{SystemRoleAdmin, SystemRoleOwner, SystemRoleTenant, SystemRoleUser} {
		if have[key] {
			return key
		}
	}
	return SystemRoleUser
}

// SortedRoles returns deterministic unique role keys.
func SortedRoles(roles []string) []string {
	seen := make(map[string]bool, len(roles))
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		if r != "" && !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	sort.Strings(out)
	return out
}
