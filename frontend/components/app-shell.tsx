"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Suspense, type ComponentType } from "react";
import { useAuth } from "@/components/auth-provider";
import { IconBills, IconDorm, IconHome, IconUser } from "@/components/icons";
import { dorm, tenant } from "@/lib/mock-data";

type NavItem = {
  href: string;
  label: string;
  icon: ComponentType<{ className?: string }>;
  active: (pathname: string) => boolean;
};

const items: NavItem[] = [
  {
    href: "/",
    label: "หน้าแรก",
    icon: IconHome,
    active: (pathname) => pathname === "/",
  },
  {
    href: "/bills",
    label: "บิล",
    icon: IconBills,
    active: (pathname) => pathname.startsWith("/bills") || pathname.startsWith("/pay"),
  },
  {
    href: "/dorm",
    label: "หอพัก",
    icon: IconDorm,
    active: (pathname) =>
      pathname.startsWith("/dorm") ||
      pathname.startsWith("/announcements") ||
      pathname.startsWith("/rules") ||
      pathname.startsWith("/contract"),
  },
  {
    href: "/me",
    label: "ฉัน",
    icon: IconUser,
    active: (pathname) => pathname.startsWith("/me") || pathname.startsWith("/move-out"),
  },
];

function NavLinkItems({ orientation, pathname }: { orientation: "row" | "column"; pathname: string }) {
  return (
    <>
      {items.map((item) => {
        const active = item.active(pathname);
        const Icon = item.icon;
        const className =
          orientation === "row"
            ? `flex min-h-14 flex-1 flex-col items-center justify-center gap-0.5 text-xs ${
                active ? "font-semibold text-accent" : "text-muted"
              }`
            : `flex min-h-11 items-center gap-3 rounded-xl px-3 text-sm ${
                active
                  ? "bg-ok-bg font-semibold text-accent-strong"
                  : "text-foreground hover:bg-background"
              }`;

        return (
          <Link
            key={item.href}
            href={item.href}
            aria-current={active ? "page" : undefined}
            className={className}
          >
            <Icon className="h-6 w-6" />
            {item.label}
          </Link>
        );
      })}
    </>
  );
}

function NavLinks({ orientation }: { orientation: "row" | "column" }) {
  const pathname = usePathname();
  return <NavLinkItems orientation={orientation} pathname={pathname} />;
}

function LogoutButton({ className }: { className?: string }) {
  const { logout } = useAuth();
  return (
    <button
      type="button"
      onClick={() => {
        void logout();
      }}
      className={className}
    >
      ออกจากระบบ
    </button>
  );
}

function SidebarAccount() {
  const { user } = useAuth();
  const displayName = user?.name ?? tenant.name;

  return (
    <div className="mt-auto rounded-2xl bg-background px-3 py-3">
      <p className="text-sm font-medium">{displayName}</p>
      <p className="text-sm text-muted">
        {tenant.building} · ห้อง {tenant.room}
      </p>
      <LogoutButton className="mt-2 text-sm font-medium text-danger" />
    </div>
  );
}

export function AppShell({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-dvh bg-background md:grid md:grid-cols-[15rem_minmax(0,1fr)]">
      <aside className="sticky top-0 hidden h-dvh flex-col border-r border-line bg-surface px-4 py-6 md:flex">
        <div className="px-3">
          <p className="text-lg font-semibold tracking-tight">{dorm.shortName}</p>
          <p className="text-sm text-muted">พอร์ทัลผู้เช่า</p>
        </div>
        <nav aria-label="เมนูหลัก" className="mt-8 flex flex-col gap-1">
          <Suspense fallback={<NavLinkItems orientation="column" pathname="" />}>
            <NavLinks orientation="column" />
          </Suspense>
        </nav>
        <SidebarAccount />
      </aside>

      <div className="flex min-h-dvh min-w-0 flex-col pb-24 md:pb-0">
        <header className="sticky top-0 z-20 border-b border-line bg-background/95 px-4 py-3 backdrop-blur md:hidden">
          <div className="mx-auto flex w-full max-w-2xl items-center justify-between gap-3">
            <div>
              <p className="text-xs text-muted">{dorm.name}</p>
              <p className="font-semibold">ห้อง {tenant.room}</p>
            </div>
            <LogoutButton className="text-sm font-medium text-danger" />
          </div>
        </header>
        <main className="mx-auto w-full max-w-2xl flex-1 px-4 py-5 md:px-8 md:py-8">{children}</main>
      </div>

      <nav
        aria-label="เมนูหลัก"
        className="fixed inset-x-0 bottom-0 z-20 flex border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] md:hidden"
      >
        <Suspense fallback={<NavLinkItems orientation="row" pathname="" />}>
          <NavLinks orientation="row" />
        </Suspense>
      </nav>
    </div>
  );
}
