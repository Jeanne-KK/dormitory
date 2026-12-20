"use client";

import { useCallback, useEffect, useState } from "react";
import { useAuth } from "@/components/auth-provider";
import { ApiError } from "@/lib/api-errors.ts";
import { Permission, hasPermission } from "@/lib/permissions.ts";
import { assignRoles, listRoles, listUsers, type RoleRecord, type UserRecord } from "@/lib/rbac-api.ts";

export function UsersAdmin() {
  const { user: currentUser, refreshUser } = useAuth();
  const canManage = hasPermission(currentUser, Permission.RolesManage);
  const [users, setUsers] = useState<UserRecord[]>([]);
  const [roles, setRoles] = useState<RoleRecord[]>([]);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const load = useCallback(async () => {
    const [nextUsers, nextRoles] = await Promise.all([listUsers(), listRoles()]);
    setUsers(nextUsers);
    setRoles(nextRoles);
  }, []);

  useEffect(() => {
    let active = true;
    async function loadInitial() {
      try {
        const [nextUsers, nextRoles] = await Promise.all([listUsers(), listRoles()]);
        if (!active) return;
        setUsers(nextUsers);
        setRoles(nextRoles);
      } catch (err) {
        if (active) setError(err instanceof ApiError ? err.message : "โหลดข้อมูลไม่สำเร็จ");
      }
    }
    void loadInitial();
    return () => {
      active = false;
    };
  }, []);

  const assignable = roles.filter((role) => role.assignable);

  return (
    <div className="flex flex-col gap-5">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">บทบาทของผู้ใช้</h1>
        <p className="mt-1 text-base text-muted">
          กำหนด role ที่ระบบกำหนดเองได้ ผู้ใช้มี baseline user และ role ระบบจะไม่ถูกส่งกลับหรือลบผ่านหน้าจอนี้
        </p>
      </header>
      {error ? <p role="alert" className="rounded-2xl bg-warning-bg px-4 py-3 text-sm text-danger">{error}</p> : null}
      {message ? <p role="status" className="rounded-2xl bg-ok-bg px-4 py-3 text-sm text-accent-strong">{message}</p> : null}
      {users.map((user) => (
        <UserRoleEditor
          key={user.id}
          user={user}
          assignable={assignable}
          canManage={canManage}
          isSelf={currentUser?.id === user.id}
          onSaved={async (text) => {
            await load();
            await refreshUser();
            setError("");
            setMessage(text);
          }}
          onError={(text) => {
            setMessage("");
            setError(text);
          }}
        />
      ))}
    </div>
  );
}

function UserRoleEditor({
  user,
  assignable,
  canManage,
  isSelf,
  onSaved,
  onError,
}: {
  user: UserRecord;
  assignable: RoleRecord[];
  canManage: boolean;
  isSelf: boolean;
  onSaved: (message: string) => Promise<void>;
  onError: (message: string) => void;
}) {
  const [selected, setSelected] = useState<number[]>(
    user.roles.filter((role) => assignable.some((item) => item.key === role.key)).map((role) => assignable.find((item) => item.key === role.key)!.id),
  );
  const [pending, setPending] = useState(false);

  async function save() {
    setPending(true);
    try {
      await assignRoles(user.id, selected);
      await onSaved(`บันทึก role ของ ${user.name} แล้ว`);
    } catch (err) {
      onError(err instanceof ApiError ? err.message : "บันทึก role ไม่สำเร็จ");
    } finally {
      setPending(false);
    }
  }

  return (
    <article className="flex flex-col gap-2 rounded-2xl border border-line bg-surface p-4">
      <div>
        <h2 className="font-semibold">{user.name}</h2>
        <p className="text-sm text-muted">{user.email} · {user.is_active ? "ใช้งาน" : "ปิดใช้งาน"}</p>
      </div>
      <div className="flex flex-wrap gap-1.5">
        {user.roles.map((role) => (
          <span key={role.key} className="rounded-full bg-background px-2 py-1 text-xs">
            {role.name} {!assignable.some((item) => item.key === role.key) ? "(ระบบดูแล)" : ""}
          </span>
        ))}
      </div>
      {canManage && !isSelf ? (
        <>
          <div className="flex flex-col gap-2">
            {assignable.map((role) => (
              <label key={role.id} className="flex items-start gap-2 text-sm">
                <input
                  type="checkbox"
                  className="mt-1"
                  checked={selected.includes(role.id)}
                  onChange={() => setSelected((current) => current.includes(role.id) ? current.filter((id) => id !== role.id) : [...current, role.id])}
                />
                <span><strong className="font-medium">{role.name}</strong><span className="block text-muted">{role.description}</span></span>
              </label>
            ))}
          </div>
          <button type="button" disabled={pending} onClick={() => void save()} className="min-h-11 self-start rounded-xl bg-accent px-4 text-sm font-medium text-white disabled:opacity-60">
            {pending ? "กำลังบันทึก…" : "บันทึก role"}
          </button>
        </>
      ) : null}
      {isSelf ? <p className="text-sm text-muted">ไม่สามารถเปลี่ยน role ของบัญชีตนเองได้</p> : null}
    </article>
  );
}
