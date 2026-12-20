import { apiRequest } from "./api-client.ts";

export type RoleRecord = {
  id: number;
  key: string;
  name: string;
  description: string;
  is_system: boolean;
  editable: boolean;
  assignable: boolean;
  permissions: string[];
};

export type PermissionRecord = {
  code: string;
  description: string;
  group: string;
  reserved: boolean;
};

export type UserRecord = {
  id: number;
  name: string;
  email: string;
  is_active: boolean;
  roles: { key: string; name: string }[];
};

export async function listRoles(): Promise<RoleRecord[]> {
  const body = await apiRequest<{ roles: RoleRecord[] }>("/api/roles");
  return body.roles ?? [];
}

export async function listPermissions(): Promise<PermissionRecord[]> {
  const body = await apiRequest<{ permissions: PermissionRecord[] }>("/api/permissions");
  return body.permissions ?? [];
}

export async function createRole(input: {
  name: string;
  description?: string;
  permissions: string[];
}): Promise<RoleRecord> {
  return apiRequest<RoleRecord>("/api/roles", { method: "POST", body: input });
}

export async function updateRole(
  id: number,
  input: { name?: string; description?: string; permissions?: string[] },
): Promise<RoleRecord> {
  return apiRequest<RoleRecord>(`/api/roles/${id}`, { method: "PATCH", body: input });
}

export async function deleteRole(id: number): Promise<void> {
  await apiRequest<void>(`/api/roles/${id}`, { method: "DELETE" });
}

export async function listUsers(): Promise<UserRecord[]> {
  const body = await apiRequest<{ users: UserRecord[] }>("/api/users?page=1&page_size=100");
  return body.users ?? [];
}

export async function assignRoles(userId: number, roleIds: number[]): Promise<void> {
  await apiRequest(`/api/users/${userId}/roles`, { method: "PUT", body: { role_ids: roleIds } });
}
