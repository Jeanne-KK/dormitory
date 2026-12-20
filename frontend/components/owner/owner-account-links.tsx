"use client";

import Link from "next/link";
import { useAuth } from "@/components/auth-provider";

export function OwnerAccountLinks() {
  const { logout } = useAuth();
  return (
    <div className="mt-4 flex flex-col gap-2">
      <Link
        href="/me"
        className="flex min-h-14 items-center rounded-2xl border border-line bg-surface px-4 text-base font-medium"
      >
        บัญชีของฉัน
      </Link>
      <button
        type="button"
        onClick={() => {
          void logout();
        }}
        className="flex min-h-14 items-center rounded-2xl border border-line bg-surface px-4 text-left text-base font-medium text-danger"
      >
        ออกจากระบบ
      </button>
    </div>
  );
}
