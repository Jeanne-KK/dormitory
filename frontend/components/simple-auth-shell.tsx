"use client";

import Link from "next/link";
import { AppShell } from "@/components/app-shell";
import { useAuth } from "@/components/auth-provider";
import { canAccessTenantPortal, homeForPermissions, roleDisplayName } from "@/lib/roles.ts";

export function SimpleAuthShell({ children }: { children: React.ReactNode }) {
  const { user, logout, status } = useAuth();
  const home = homeForPermissions(user);

  return (
    <div className="min-h-dvh bg-background">
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex w-full max-w-2xl items-center justify-between gap-3 px-4 py-3">
          <div>
            <Link href={home} className="text-lg font-semibold tracking-tight">
              โดมิ
            </Link>
            {user ? <p className="text-sm text-muted">{roleDisplayName(user)}</p> : null}
          </div>
          <div className="flex items-center gap-3">
            {status === "authenticated" ? (
              <>
                <Link href="/me" className="text-sm font-medium text-accent">
                  บัญชีของฉัน
                </Link>
                <button
                  type="button"
                  onClick={() => {
                    void logout();
                  }}
                  className="min-h-11 rounded-2xl px-3 text-sm font-medium text-danger"
                >
                  ออกจากระบบ
                </button>
              </>
            ) : null}
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-2xl px-4 py-6">{children}</main>
    </div>
  );
}

export function RoleAwareShell({ children }: { children: React.ReactNode }) {
  const { user } = useAuth();
  if (canAccessTenantPortal(user)) {
    return <AppShell>{children}</AppShell>;
  }
  return <SimpleAuthShell>{children}</SimpleAuthShell>;
}
