"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Suspense, type ComponentType } from "react";
import { BuildingSwitcher } from "@/components/owner/building-switcher";
import {
  IconBills,
  IconChart,
  IconGrid,
  IconMegaphone,
  IconMeter,
  IconMore,
  IconOverview,
  IconSettings,
  IconSlip,
  IconUsers,
} from "@/components/icons";
import { useAuth } from "@/components/auth-provider";
import { useOwner } from "@/components/owner/owner-provider";
import { owner } from "@/lib/owner-data";
import { canAccessOwnerNav, type AccessSubject, type OwnerNavKey } from "@/lib/roles.ts";

type NavItem = {
  href: string;
  label: string;
  mobileLabel?: string;
  icon: ComponentType<{ className?: string }>;
  mobile?: boolean;
  accessKey?: OwnerNavKey;
  match: (path: string) => boolean;
};

const navGroups: { title: string; items: NavItem[] }[] = [
  {
    title: "ภาพรวม",
    items: [{ href: "/owner", label: "ภาพรวม", icon: IconOverview, mobile: true, accessKey: "overview", match: (p) => p === "/owner" }],
  },
  {
    title: "ห้องและผู้เช่า",
    items: [
      { href: "/owner/rooms", label: "ผังห้อง", icon: IconGrid, mobile: true, accessKey: "rooms", match: (p) => p.startsWith("/owner/rooms") },
      { href: "/owner/tenants", label: "รายชื่อผู้เช่า", icon: IconUsers, accessKey: "tenants", match: (p) => p.startsWith("/owner/tenants") },
    ],
  },
  {
    title: "การเงิน",
    items: [
      { href: "/owner/meters", label: "จดมิเตอร์", icon: IconMeter, mobile: true, accessKey: "meters", match: (p) => p.startsWith("/owner/meters") },
      {
        href: "/owner/billing",
        label: "ออกบิล",
        mobileLabel: "บิล",
        icon: IconBills,
        mobile: true,
        accessKey: "billing",
        match: (p) => p.startsWith("/owner/billing"),
      },
      { href: "/owner/payments", label: "ตรวจสลิป", icon: IconSlip, accessKey: "payments", match: (p) => p.startsWith("/owner/payments") },
    ],
  },
  {
    title: "บริการ",
    items: [
      { href: "/owner/announcements", label: "ประกาศ", icon: IconMegaphone, accessKey: "announcements", match: (p) => p.startsWith("/owner/announcements") },
      { href: "/owner/reports", label: "รายงาน", icon: IconChart, accessKey: "reports", match: (p) => p.startsWith("/owner/reports") },
    ],
  },
  {
    title: "ตั้งค่า",
    items: [
      { href: "/owner/settings", label: "ตั้งค่า", icon: IconSettings, accessKey: "settings", match: (p) => p.startsWith("/owner/settings") },
      { href: "/owner/more", label: "เพิ่มเติม", icon: IconMore, mobile: true, match: (p) => p.startsWith("/owner/more") },
    ],
  },
];

function canSeeItem(subject: AccessSubject | null | undefined, item: NavItem): boolean {
  if (item.href === "/owner/more") {
    return navGroups.some((group) => group.items.some((candidate) => candidate !== item && candidate.accessKey && canAccessOwnerNav(subject, candidate.accessKey)));
  }
  return item.accessKey ? canAccessOwnerNav(subject, item.accessKey) : false;
}

const morePaths = [
  "/owner/tenants",
  "/owner/payments",
  "/owner/announcements",
  "/owner/reports",
  "/owner/settings",
];

function SideNavLinks({ pathname, subject }: { pathname: string; subject: AccessSubject | null | undefined }) {
  return (
    <nav aria-label="เมนูเจ้าของหอ" className="mt-6 flex flex-col gap-6">
      {navGroups.map((group) => (
        <div key={group.title}>
          <p className="mb-2 px-3 text-xs font-semibold uppercase tracking-wide text-muted">{group.title}</p>
          <ul className="flex flex-col gap-1">
            {group.items
              .filter((item) => item.href !== "/owner/more")
              .filter((item) => canSeeItem(subject, item))
              .map((item) => {
                const active = item.match(pathname);
                const Icon = item.icon;
                return (
                  <li key={item.href}>
                    <Link
                      href={item.href}
                      aria-current={active ? "page" : undefined}
                      className={`flex min-h-11 items-center gap-3 rounded-xl px-3 text-base ${
                        active ? "bg-ok-bg font-semibold text-room-occupied" : "hover:bg-background"
                      }`}
                    >
                      <Icon className="h-6 w-6 shrink-0" />
                      {item.label}
                    </Link>
                  </li>
                );
              })}
          </ul>
        </div>
      ))}
    </nav>
  );
}

function SideNav() {
  const pathname = usePathname();
  const { user } = useAuth();
  return <SideNavLinks pathname={pathname} subject={user} />;
}

function MobileNavLinks({ pathname, subject }: { pathname: string; subject: AccessSubject | null | undefined }) {
  const mobileItems = navGroups.flatMap((g) => g.items.filter((i) => i.mobile && canSeeItem(subject, i)));
  if (mobileItems.length === 0) return null;
  return (
    <nav
      aria-label="เมนูล่าง"
      className="fixed inset-x-0 bottom-0 z-30 flex border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] md:hidden"
    >
      {mobileItems.map((item) => {
        const Icon = item.icon;
        let active = item.match(pathname);
        if (item.href === "/owner/more") {
          active = morePaths.some((p) => pathname.startsWith(p)) || pathname === "/owner/more";
        }
        return (
          <Link
            key={item.href}
            href={item.href}
            aria-current={active ? "page" : undefined}
            className={`flex min-h-14 flex-1 flex-col items-center justify-center gap-0.5 px-1 text-xs ${
              active ? "font-semibold text-owner-primary" : "text-muted"
            }`}
          >
            <Icon className="h-6 w-6" />
            <span className="wrap-anywhere text-center leading-tight">{item.mobileLabel ?? item.label}</span>
          </Link>
        );
      })}
    </nav>
  );
}

function MobileNav() {
  const pathname = usePathname();
  const { user } = useAuth();
  return <MobileNavLinks pathname={pathname} subject={user} />;
}


function OwnerAccount() {
  const { user, logout } = useAuth();
  const { dorm } = useOwner();
  const displayName = user?.name ?? owner.name;

  return (
    <div className="mt-auto rounded-2xl bg-background px-3 py-3">
      <p className="text-base font-medium">{displayName}</p>
      <p className="text-base text-muted">{dorm?.name ?? "—"}</p>
      <div className="mt-2 flex flex-col items-start gap-1">
        <Link href="/me" className="text-sm font-medium text-owner-primary">
          บัญชีของฉัน
        </Link>
        <button
          type="button"
          onClick={() => {
            void logout();
          }}
          className="text-sm font-medium text-danger"
        >
          ออกจากระบบ
        </button>
      </div>
    </div>
  );
}


function OwnerMobileTitle() {
  const { user } = useAuth();
  const { dorm } = useOwner();
  const greeting = user?.name ?? owner.greetingName;
  return (
    <div className="md:hidden">
      <p className="text-sm text-muted">{dorm?.name ?? "—"}</p>
      <p className="text-base font-semibold">เจ้าของหอ: {greeting}</p>
    </div>
  );
}

function OwnerMobileLogout() {
  const { logout } = useAuth();
  return (
    <button
      type="button"
      onClick={() => {
        void logout();
      }}
      className="min-h-11 text-sm font-medium text-danger md:hidden"
    >
      ออกจากระบบ
    </button>
  );
}

export function OwnerShell({ children }: { children: React.ReactNode }) {
  const { dorm } = useOwner();
  return (
    <div className="min-h-dvh bg-background md:grid md:grid-cols-[15.5rem_minmax(0,1fr)]">
      <aside className="sticky top-0 hidden h-dvh flex-col border-r border-line bg-surface px-4 py-6 md:flex">
        <div className="px-2">
          <p className="text-lg font-semibold tracking-tight">{dorm?.shortName ?? "โดมิ"}</p>
          <p className="text-base text-muted">พอร์ทัลเจ้าของหอ</p>
        </div>
        <Suspense fallback={<SideNavLinks pathname="" subject={null} />}>
          <SideNav />
        </Suspense>
        <OwnerAccount />
      </aside>

      <div className="flex min-h-dvh min-w-0 flex-col pb-24 md:pb-0">
        <header className="sticky top-0 z-20 border-b border-line bg-background/95 px-4 py-3 backdrop-blur">
          <div className="mx-auto flex w-full max-w-7xl flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <OwnerMobileTitle />
              <div className="flex items-center gap-3">
                <BuildingSwitcher />
                <OwnerMobileLogout />
              </div>
            </div>
          </div>
        </header>
        <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-5 text-base md:px-8 md:py-8">{children}</main>
      </div>
      <Suspense fallback={<MobileNavLinks pathname="" subject={null} />}>
        <MobileNav />
      </Suspense>
    </div>
  );
}
