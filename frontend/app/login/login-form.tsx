"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { AuthAltLink, AuthPageFrame, Field, FormError, SubmitButton, inputClassName } from "@/components/auth-form";
import { useAuth } from "@/components/auth-provider";
import { ApiError } from "@/lib/api-errors.ts";
import { validateLogin } from "@/lib/auth-validation.ts";
import { postLoginPath } from "@/lib/roles.ts";

export function LoginForm() {
  const { login } = useAuth();
  const router = useRouter();
  const searchParams = useSearchParams();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState("");
  const [pending, setPending] = useState(false);

  async function onSubmit(event: React.FormEvent) {
    event.preventDefault();
    const errors = validateLogin({ email, password });
    setFieldErrors(errors);
    setFormError("");
    if (Object.keys(errors).length > 0) {
      return;
    }

    setPending(true);
    try {
      const user = await login(email.trim().toLowerCase(), password);
      router.replace(postLoginPath(user, searchParams.get("next")));
    } catch (err) {
      setFormError(err instanceof ApiError ? err.message : "เกิดข้อผิดพลาด กรุณาลองใหม่");
    } finally {
      setPending(false);
    }
  }

  return (
    <AuthPageFrame title="เข้าสู่ระบบ" description="ใช้สำหรับลูกบ้าน เจ้าของหอ และผู้ดูแลระบบ">
      <form className="flex flex-col gap-4" onSubmit={onSubmit} noValidate>
        <FormError message={formError} />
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
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            maxLength={128}
          />
        </Field>
        <SubmitButton pending={pending} label="เข้าสู่ระบบ" />
      </form>
      <AuthAltLink href="/register" prompt="ยังไม่มีบัญชี?" action="สมัครสมาชิก" />
    </AuthPageFrame>
  );
}
