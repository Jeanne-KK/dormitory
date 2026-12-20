"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { useAuth } from "@/components/auth-provider";
import { ApiError } from "@/lib/api-errors.ts";
import { Permission, hasPermission } from "@/lib/permissions.ts";
import {
  createRole,
  deleteRole,
  listPermissions,
  listRoles,
  updateRole,
  type PermissionRecord,
  type RoleRecord,
} from "@/lib/rbac-api.ts";

const inputClass = "min-h-11 w-full rounded-xl border border-line bg-surface px-3 text-sm";

export function RolesAdmin() {
  const { user, refreshUser } = useAuth();
  const canManage = hasPermission(user, Permission.RolesManage);
  const [roles, setRoles] = useState<RoleRecord[]>([]);
  const [permissions, setPermissions] = useState<PermissionRecord[]>([]);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [pending, setPending] = useState(false);

  const load = useCallback(async () => {
    const [nextRoles, nextPermissions] = await Promise.all([listRoles(), listPermissions()]);
    setRoles(nextRoles);
    setPermissions(nextPermissions);
  }, []);

  useEffect(() => {
    let active = true;
    async function loadInitial() {
      try {
        const [nextRoles, nextPermissions] = await Promise.all([listRoles(), listPermissions()]);
        if (!active) return;
        setRoles(nextRoles);
        setPermissions(nextPermissions);
      } catch (err) {
        if (active) setError(err instanceof ApiError ? err.message : "โหลดข้อมูลไม่สำเร็จ");
      }
    }
    void loadInitial();
    return () => {
      active = false;
    };
  }, []);

  const grouped = useMemo(() => {
    const groups = new Map<string, PermissionRecord[]>();
    for (const permission of permissions) {
      const key = permission.group || "อื่น ๆ";
      groups.set(key, [...(groups.get(key) ?? []), permission]);
    }
    return [...groups.entries()];
  }, [permissions]);

  function resetForm() {
    setEditingId(null);
    setName("");
    setDescription("");
    setSelected([]);
    setError("");
  }

  function edit(role: RoleRecord) {
    if (!role.editable) return;
    setEditingId(role.id);
    setName(role.name);
    setDescription(role.description);
    setSelected(role.permissions.filter((code) => !permissions.find((p) => p.code === code)?.reserved));
    setError("");
    setMessage("");
  }

  function toggle(code: string, reserved: boolean) {
    if (reserved) return;
    setSelected((current) => (current.includes(code) ? current.filter((c) => c !== code) : [...current, code]));
  }

  async function save() {
    setError("");
    setMessage("");
    if (name.trim().length < 2) {
      setError("ชื่อ role ต้องมีอย่างน้อย 2 ตัวอักษร");
      return;
    }
    const allowed = selected.filter((code) => {
      const permission = permissions.find((item) => item.code === code);
      return Boolean(permission && !permission.reserved);
    });
    setPending(true);
    try {
      if (editingId === null) {
        await createRole({ name: name.trim(), description: description.trim(), permissions: allowed });
      } else {
        await updateRole(editingId, { name: name.trim(), description: description.trim(), permissions: allowed });
      }
      await load();
      await refreshUser();
      setMessage("บันทึก role แล้ว สิทธิ์ใหม่มีผลกับคำขอถัดไปทันที");
      resetForm();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "บันทึกไม่สำเร็จ");
    } finally {
      setPending(false);
    }
  }

  async function remove(role: RoleRecord) {
    if (!role.editable || !window.confirm(`ลบ role "${role.name}" หรือไม่`)) return;
    setError("");
    setMessage("");
    try {
      await deleteRole(role.id);
      await load();
      if (editingId === role.id) resetForm();
      setMessage("ลบ role แล้ว");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "ลบไม่สำเร็จ");
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">บทบาทและสิทธิ์</h1>
        <p className="mt-1 text-base text-muted">
          สิทธิ์จริงมาจาก permission ที่ผูกกับ role ระบบแก้ไม่ได้ ส่วน custom role เลือกได้เฉพาะ permission ที่ใช้งานอยู่และไม่สงวน
        </p>
      </header>
      {error ? <p role="alert" className="rounded-2xl bg-warning-bg px-4 py-3 text-sm text-danger">{error}</p> : null}
      {message ? <p role="status" className="rounded-2xl bg-ok-bg px-4 py-3 text-sm text-accent-strong">{message}</p> : null}

      <section className="flex flex-col gap-3">
        <h2 className="text-lg font-semibold">รายการ role</h2>
        {roles.map((role) => (
          <article key={role.id} className="rounded-2xl border border-line bg-surface p-4">
            <div className="flex flex-wrap items-center gap-2">
              <h3 className="font-semibold">{role.name}</h3>
              <code className="rounded bg-background px-2 py-0.5 text-xs text-muted">{role.key}</code>
              <span className="rounded-full bg-background px-2 py-0.5 text-xs text-muted">
                {role.is_system ? "role ระบบ · อ่านอย่างเดียว" : "custom role"}
              </span>
            </div>
            {role.description ? <p className="mt-1 text-sm text-muted">{role.description}</p> : null}
            <div className="mt-3 flex flex-wrap gap-1.5">
              {role.permissions.map((code) => (
                <span key={code} className="rounded-lg border border-line px-2 py-1 text-xs">{code}</span>
              ))}
            </div>
            {canManage && role.editable ? (
              <div className="mt-3 flex gap-2">
                <button type="button" onClick={() => edit(role)} className="min-h-11 rounded-xl border border-line px-3 text-sm font-medium">แก้ไข</button>
                <button type="button" onClick={() => void remove(role)} className="min-h-11 rounded-xl px-3 text-sm font-medium text-danger">ลบ</button>
              </div>
            ) : null}
          </article>
        ))}
      </section>

      {canManage ? (
        <section className="flex flex-col gap-4 rounded-2xl border border-line bg-surface p-4">
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-lg font-semibold">{editingId === null ? "สร้าง custom role" : "แก้ไข custom role"}</h2>
            {editingId !== null ? <button type="button" onClick={resetForm} className="min-h-11 px-2 text-sm font-medium text-accent">ยกเลิกการแก้ไข</button> : null}
          </div>
          <label className="flex flex-col gap-1 text-sm">ชื่อ role
            <input className={inputClass} value={name} onChange={(event) => setName(event.target.value)} maxLength={100} />
          </label>
          <label className="flex flex-col gap-1 text-sm">คำอธิบาย
            <input className={inputClass} value={description} onChange={(event) => setDescription(event.target.value)} maxLength={255} />
          </label>
          <p className="text-sm text-muted">เลือก permission ที่ให้ role นี้ — code ที่สงวนสำหรับ admin และ code ที่หมดอายุจะไม่แสดงให้เลือก</p>
          {grouped.map(([group, items]) => (
            <fieldset key={group} className="rounded-xl border border-line p-3">
              <legend className="px-1 text-sm font-medium">{group}</legend>
              <div className="flex flex-col gap-2">
                {items.filter((item) => !item.reserved).map((permission) => (
                  <label key={permission.code} className="flex items-start gap-2 text-sm">
                    <input type="checkbox" className="mt-1" checked={selected.includes(permission.code)} onChange={() => toggle(permission.code, permission.reserved)} />
                    <span><code className="text-xs">{permission.code}</code><span className="block text-muted">{permission.description}</span></span>
                  </label>
                ))}
              </div>
            </fieldset>
          ))}
          <button type="button" disabled={pending} onClick={() => void save()} className="min-h-11 rounded-xl bg-accent px-4 font-medium text-white disabled:opacity-60">
            {pending ? "กำลังบันทึก…" : editingId === null ? "สร้าง role" : "บันทึกการแก้ไข"}
          </button>
        </section>
      ) : null}
    </div>
  );
}
