"use client";

import Link from "next/link";
import { useAuth } from "@/components/auth-provider";
import { Permission, hasPermission } from "@/lib/permissions.ts";

export function AdminPlaceholder() {
  const { user } = useAuth();

  const canReadRoles = hasPermission(user, Permission.RolesRead);
  const canReadUsers = hasPermission(user, Permission.UsersRead);
  return (
    <div className="flex flex-col gap-5">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">หน้าผู้ดูแลระบบ</h1>
        <p className="mt-2 text-base text-muted">
          สวัสดี{user?.name ? ` ${user.name}` : ""} เลือกงานที่บัญชีนี้ได้รับสิทธิ์
        </p>
      </header>
      {canReadRoles ? (
        <Link href="/admin/roles" className="flex min-h-11 items-center rounded-2xl border border-line bg-surface px-4 font-medium text-accent">
          จัดการบทบาทและสิทธิ์
        </Link>
      ) : null}
      {canReadUsers ? (
        <Link href="/admin/users" className="flex min-h-11 items-center rounded-2xl border border-line bg-surface px-4 font-medium text-accent">
          จัดการบทบาทของผู้ใช้
        </Link>
      ) : null}
      {!canReadRoles && !canReadUsers ? (
        <p className="rounded-2xl border border-line bg-surface px-4 py-3 text-base text-muted">
          บัญชีนี้ไม่มีสิทธิ์ดูข้อมูลผู้ใช้หรือสิทธิ์การใช้งาน
        </p>
      ) : null}
      <Link href="/me" className="inline-flex min-h-11 items-center font-medium text-accent">
        ไปที่บัญชีของฉัน
      </Link>
    </div>
  );
}
