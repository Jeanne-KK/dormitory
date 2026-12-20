import type { Metadata } from "next";
import { Suspense } from "react";
import { SessionLoading } from "@/components/auth-guard";
import { LoginForm } from "./login-form";

export const metadata: Metadata = {
  title: "เข้าสู่ระบบ",
};

export default function LoginPage() {
  return (
    <Suspense fallback={<SessionLoading />}>
      <LoginForm />
    </Suspense>
  );
}
