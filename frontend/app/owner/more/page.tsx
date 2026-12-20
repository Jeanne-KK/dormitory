import Link from "next/link";
import { OwnerAccountLinks } from "@/components/owner/owner-account-links";
import {
  IconMegaphone,
  IconChart,
  IconSettings,
  IconSlip,
  IconUsers,
} from "@/components/icons";

const links = [
  { href: "/owner/tenants", label: "รายชื่อผู้เช่า", icon: IconUsers },
  { href: "/owner/payments", label: "ตรวจสลิป", icon: IconSlip },
  { href: "/owner/announcements", label: "ประกาศ", icon: IconMegaphone },
  { href: "/owner/reports", label: "รายงาน", icon: IconChart },
  { href: "/owner/settings", label: "ตั้งค่า", icon: IconSettings },
];

export default function OwnerMorePage() {
  return (
    <div className="flex flex-col gap-4">
      <header>
        <h1 className="text-2xl font-semibold">เพิ่มเติม</h1>
        <p className="text-base text-muted">เมนูอื่นๆ สำหรับมือถือ</p>
      </header>
      <ul className="grid gap-2">
        {links.map((item) => {
          const Icon = item.icon;
          return (
            <li key={item.href}>
              <Link
                href={item.href}
                className="flex min-h-14 items-center gap-3 rounded-2xl border border-line bg-surface px-4 text-base font-medium"
              >
                <Icon className="h-6 w-6 text-[var(--color-owner-primary)]" />
                {item.label}
              </Link>
            </li>
          );
        })}
      </ul>
      <OwnerAccountLinks />
    </div>
  );
}