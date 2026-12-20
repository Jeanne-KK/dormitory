"use client";

import { useState } from "react";
import { Field, FormError, SubmitButton, inputClassName } from "@/components/auth-form";
import { useAuth } from "@/components/auth-provider";
import { ApiError } from "@/lib/api-errors.ts";
import { validateChangePassword, validateProfile } from "@/lib/auth-validation.ts";
import { contract } from "@/lib/mock-data";
import { LinkRow } from "@/components/link-row";
import { canAccessTenantPortal, roleDisplayName } from "@/lib/roles.ts";
import { Permission, hasPermission } from "@/lib/permissions.ts";

export function MePage() {
  const { user, updateProfile, changePassword, logout } = useAuth();
  const [name, setName] = useState(user?.name ?? "");
  const [phone, setPhone] = useState(user?.phone ?? "");
  const [profileErrors, setProfileErrors] = useState<Record<string, string>>({});
  const [profileMessage, setProfileMessage] = useState("");
  const [profileError, setProfileError] = useState("");
  const [profilePending, setProfilePending] = useState(false);

  const [oldPassword, setOldPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [passwordErrors, setPasswordErrors] = useState<Record<string, string>>({});
  const [passwordMessage, setPasswordMessage] = useState("");
  const [passwordError, setPasswordError] = useState("");
  const [passwordPending, setPasswordPending] = useState(false);

  if (!user) {
    return (
      <div className="flex flex-col gap-6">
        <header>
          <h1 className="text-2xl font-semibold tracking-tight">บัญชีของฉัน</h1>
          <p className="mt-1 text-base text-muted">กำลังโหลดข้อมูลบัญชี…</p>
        </header>
        <div className="h-40 rounded-2xl border border-line bg-surface" aria-hidden="true" />
        <div className="h-40 rounded-2xl border border-line bg-surface" aria-hidden="true" />
      </div>
    );
  }

  async function onSaveProfile(event: React.FormEvent) {
    event.preventDefault();
    const errors = validateProfile({ name, phone });
    setProfileErrors(errors);
    setProfileError("");
    setProfileMessage("");
    if (Object.keys(errors).length > 0) {
      return;
    }

    setProfilePending(true);
    try {
      await updateProfile({ name: name.trim(), phone: phone.trim() });
      setProfileMessage("บันทึกข้อมูลแล้ว");
    } catch (err) {
      setProfileError(err instanceof ApiError ? err.message : "เกิดข้อผิดพลาด กรุณาลองใหม่");
    } finally {
      setProfilePending(false);
    }
  }

  async function onChangePassword(event: React.FormEvent) {
    event.preventDefault();
    const errors = validateChangePassword({ oldPassword, newPassword });
    setPasswordErrors(errors);
    setPasswordError("");
    setPasswordMessage("");
    if (Object.keys(errors).length > 0) {
      return;
    }

    setPasswordPending(true);
    try {
      const result = await changePassword(oldPassword, newPassword);
      setOldPassword("");
      setNewPassword("");
      if (result.current_session_kept) {
        setPasswordMessage("เปลี่ยนรหัสผ่านแล้ว เซสชันนี้อยู่ต่อได้");
      } else {
        setPasswordMessage("เปลี่ยนรหัสผ่านแล้ว เครื่องอื่นถูกออกจากระบบ หากเข้าใช้ไม่ได้หลังโทเคนหมดอายุ ให้เข้าสู่ระบบใหม่");
      }
    } catch (err) {
      setPasswordError(err instanceof ApiError ? err.message : "เกิดข้อผิดพลาด กรุณาลองใหม่");
    } finally {
      setPasswordPending(false);
    }
  }

  const initial = user.name.trim().slice(0, 1) || "?";

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <div
          aria-hidden="true"
          className="flex h-14 w-14 items-center justify-center rounded-full bg-accent text-lg font-semibold text-white"
        >
          {initial}
        </div>
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">{user.name}</h1>
          <p className="text-sm text-muted">
            {roleDisplayName(user)} · {user.email}
          </p>
        </div>
      </header>

      <form className="flex flex-col gap-4 rounded-2xl border border-line bg-surface p-4" onSubmit={onSaveProfile} noValidate>
        <h2 className="text-lg font-semibold">ข้อมูลบัญชี</h2>
        <FormError message={profileError} />
        {profileMessage ? <p className="text-sm text-accent-strong">{profileMessage}</p> : null}
        <Field label="ชื่อ" error={profileErrors.name}>
          <input
            className={inputClassName}
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={100}
          />
        </Field>
        <Field label="อีเมล">
          <input className={inputClassName} type="email" value={user.email} disabled />
        </Field>
        <Field label="เบอร์โทร" error={profileErrors.phone}>
          <input
            className={inputClassName}
            type="tel"
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
            maxLength={32}
          />
        </Field>
        <p className="text-sm text-muted">บทบาท: {roleDisplayName(user)} (เปลี่ยนเองไม่ได้)</p>
        {hasPermission(user, Permission.AccountProfileUpdate) ? (
          <SubmitButton pending={profilePending} label="บันทึก" />
        ) : null}
      </form>

      <form className="flex flex-col gap-4 rounded-2xl border border-line bg-surface p-4" onSubmit={onChangePassword} noValidate>
        <h2 className="text-lg font-semibold">เปลี่ยนรหัสผ่าน</h2>
        <FormError message={passwordError} />
        {passwordMessage ? <p className="text-sm text-accent-strong">{passwordMessage}</p> : null}
        <Field label="รหัสผ่านปัจจุบัน" error={passwordErrors.oldPassword}>
          <input
            className={inputClassName}
            type="password"
            autoComplete="current-password"
            value={oldPassword}
            onChange={(e) => setOldPassword(e.target.value)}
            maxLength={128}
          />
        </Field>
        <Field label="รหัสผ่านใหม่" error={passwordErrors.newPassword}>
          <input
            className={inputClassName}
            type="password"
            autoComplete="new-password"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
            maxLength={128}
          />
        </Field>
        <SubmitButton pending={passwordPending} label="เปลี่ยนรหัสผ่าน" />
      </form>

      {canAccessTenantPortal(user) ? (
        <div className="flex flex-col gap-3">
          <LinkRow href="/contract" title="สัญญาเช่า" description="ค่าเช่า มัดจำ และวันสิ้นสุด" />
          <LinkRow href="/move-out" title="แจ้งย้ายออก" description={`ล่วงหน้า ${contract.noticeDays} วัน`} />
        </div>
      ) : null}

      <button
        type="button"
        onClick={() => {
          void logout();
        }}
        className="min-h-11 self-start rounded-2xl px-4 text-base font-medium text-danger"
      >
        ออกจากระบบ
      </button>
    </div>
  );
}
