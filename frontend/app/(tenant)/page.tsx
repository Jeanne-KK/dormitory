"use client";

import Link from "next/link";
import { useAuth } from "@/components/auth-provider";
import { useTenant } from "@/components/tenant/tenant-provider";
import { DueCard } from "@/components/due-card";
import { RecentRent } from "@/components/recent-rent";

export default function HomePage() {
  const { user } = useAuth();
  const { contract, bills, status } = useTenant();

  const openBill = bills.find((bill) => bill.status !== "paid") ?? null;
  const actions = [
    { href: "/bills", title: "บิลทั้งหมด", detail: "ยอดค้างและประวัติ" },
    { href: openBill ? `/pay/${openBill.id}` : "/bills", title: "อัปโหลดสลิป", detail: "ส่งรูปหลังโอน" },
    { href: "/contract", title: "สัญญา", detail: "ห้องและมัดจำ" },
    { href: "/announcements", title: "ประกาศ", detail: "ข่าวจากหอ" },
    { href: "/rules", title: "กฎหอ", detail: "การใช้พื้นที่" },
    {
      href: "/move-out",
      title: "แจ้งย้ายออก",
      detail: `ล่วงหน้า ${contract?.settings.notice_days ?? 30} วัน`,
    },
  ];

  return (
    <div className="flex flex-col gap-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">สวัสดี, {user?.name ?? "ผู้เช่า"}</h1>
        <p className="mt-1 text-sm text-muted">
          {contract
            ? `${contract.room.building_label || contract.room.building_code} · ห้อง ${contract.room.number}`
            : "— ยังไม่มีห้องที่ผูกกับบัญชี —"}
        </p>
      </header>

      {status === "no-contract" ? (
        <p className="rounded-2xl border border-line bg-surface px-4 py-6 text-center text-muted">
          บัญชีนี้ยังไม่ได้ผูกกับห้องพัก โปรดติดต่อเจ้าของหอพัก
        </p>
      ) : (
        <DueCard />
      )}

      <section>
        <h2 className="mb-3 text-base font-semibold">ทำรายการ</h2>
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          {actions.map((action) => (
            <li key={action.title}>
              <Link
                href={action.href}
                className="flex min-h-16 flex-col justify-center rounded-2xl border border-line bg-surface px-3 py-3 transition-colors hover:bg-white"
              >
                <span className="font-medium">{action.title}</span>
                <span className="text-sm text-muted">{action.detail}</span>
              </Link>
            </li>
          ))}
        </ul>
      </section>

      <RecentRent />
    </div>
  );
}
