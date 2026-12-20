"use client";

import Link from "next/link";
import { useAuth } from "@/components/auth-provider";

export function WaitingPanel() {
  const { user } = useAuth();

  return (
    <div className="flex flex-col gap-5">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">ยังไม่ได้ผูกกับห้องพัก</h1>
        <p className="mt-2 text-base text-muted">
          สวัสดี{user?.name ? ` ${user.name}` : ""} บัญชีของคุณมีบทบาทเป็นผู้ใช้
          เมื่อเจ้าของหอผูกบัญชีนี้กับห้องแล้ว จะเข้าใช้งานพอร์ทัลลูกบ้านได้
        </p>
      </header>
      <Link href="/me" className="inline-flex min-h-11 items-center font-medium text-accent">
        จัดการบัญชีของฉัน
      </Link>
    </div>
  );
}
