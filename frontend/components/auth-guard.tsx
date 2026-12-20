"use client";

import { Suspense, useEffect } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useAuth } from "@/components/auth-provider";
import { postLoginPath, resolveAuthRedirect } from "@/lib/roles.ts";

export function SessionLoading() {
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-background px-4"
      role="status"
      aria-live="polite"
    >
      <p className="text-base text-muted">กำลังโหลด…</p>
    </div>
  );
}

/**
 * Redirects using the session's effective permissions, but always leaves
 * {children} in the tree. Backend authorization remains authoritative.
 * Returning a loading screen in place of children drops the page and
 * layout segments, which Next.js 16 cannot validate for instant navigation.
 */
export function AuthGuard({ children }: { children: React.ReactNode }) {
  return (
    <>
      <Suspense fallback={<SessionLoading />}>
        <AuthRedirect />
      </Suspense>
      {children}
    </>
  );
}

function AuthRedirect() {
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const router = useRouter();
  const { status, user } = useAuth();

  const authenticated = status === "authenticated";
  const decision =
    status === "loading"
      ? null
      : resolveAuthRedirect({
          pathname,
          isAuthenticated: authenticated,
          permissions: user?.permissions,
          roles: user?.roles,
        });

  useEffect(() => {
    if (!decision || decision.type !== "redirect") {
      return;
    }
    let href = decision.href;
    if (authenticated && (pathname === "/login" || pathname === "/register")) {
      href = postLoginPath(user, searchParams.get("next"));
    }
    router.replace(href);
  }, [authenticated, decision, pathname, router, searchParams, user]);

  if (status === "loading" || !decision || decision.type === "redirect") {
    return <SessionLoading />;
  }
  return null;
}
