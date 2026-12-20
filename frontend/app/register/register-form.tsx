"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { AuthAltLink, AuthPageFrame, Field, FormError, SubmitButton, inputClassName } from "@/components/auth-form";
import { useAuth } from "@/components/auth-provider";
import { ApiError } from "@/lib/api-errors.ts";
import { validateRegister } from "@/lib/auth-validation.ts";
import { homeForPermissions } from "@/lib/roles.ts";

export function RegisterForm() {
  const { register } = useAuth();
  const router = useRouter();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState("");
  const [pending, setPending] = useState(false);

  async function onSubmit(event: React.FormEvent) {
    event.preventDefault();
    const errors = validateRegister({ name, email, password });
    setFieldErrors(errors);
    setFormError("");
    if (Object.keys(errors).length > 0) {
      return;
    }

    setPending(true);
    try {
      const user = await register(name.trim(), email.trim().toLowerCase(), password);
      router.replace(homeForPermissions(user));
    } catch (err) {
      setFormError(err instanceof ApiError ? err.message : "เกิดข้อผิดพลาด กรุณาลองใหม่");
    } finally {
      setPending(false);
    }
  }

  return (
    <AuthPageFrame title="สมัครสมาชิก" description="บัญชีใหม่จะได้สิทธิ์พื้นฐานของผู้ใช้ จนกว่าจะถูกผูกกับห้องพัก">
      <form className="flex flex-col gap-4" onSubmit={onSubmit} noValidate>
        <FormError message={formError} />
        <Field label="ชื่อ" error={fieldErrors.name}>
          <input
            className={inputClassName}
            type="text"
            autoComplete="name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={100}
          />
        </Field>
        <Field label="อีเมล" error={fieldErrors.email}>
          <input
            className={inputClassName}
            type="email"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            maxLength={255}
          />
        </Field>
        <Field label="รหัสผ่าน" error={fieldErrors.password}>
          <input
            className={inputClassName}
            type="password"
            autoComplete="new-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            maxLength={128}
          />
        </Field>
        <p className="text-sm text-muted">รหัสผ่านต้องยาว 8 ถึง 128 ตัวอักษร</p>
        <SubmitButton pending={pending} label="สมัครสมาชิก" />
      </form>
      <AuthAltLink href="/login" prompt="มีบัญชีอยู่แล้ว?" action="เข้าสู่ระบบ" />
    </AuthPageFrame>
  );
}
