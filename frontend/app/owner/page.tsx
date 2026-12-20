"use client";

import Link from "next/link";
import { RevenueChart } from "@/components/owner/revenue-chart";
import { useAuth } from "@/components/auth-provider";
import { useOwner } from "@/components/owner/owner-provider";
import { seedRevenue, getRoom } from "@/lib/owner-data";
import { formatBaht, formatThaiDate } from "@/lib/format";

export default function OwnerOverviewPage() {
  const {
    bills,
    slips,
    contractEndingSoon,
    occupancyRate,
    monthRevenue,
    monthExpected,
    overdueOutstanding,
    vacantCount,
    rooms,
    dorm,
    meterPeriod,
    today,
    loadStatus,
    loadError,
    reload,
  } = useOwner();
  const { user } = useAuth();

  if (loadStatus === "loading") {
    return (
      <div className="flex flex-col gap-4">
        <p className="text-base text-muted" role="status">
          กำลังโหลดข้อมูลหอพัก…
        </p>
      </div>
    );
  }

  if (loadStatus === "error") {
    return (
      <div className="rounded-2xl border border-line bg-surface p-4">
        <h1 className="text-lg font-semibold">โหลดข้อมูลไม่สำเร็จ</h1>
        <p className="mt-2 text-base text-muted">{loadError}</p>
        <button
          type="button"
          onClick={() => {
            void reload();
          }}
          className="mt-4 min-h-11 rounded-2xl bg-owner-primary px-5 font-semibold text-white"
        >
          ลองใหม่
        </button>
      </div>
    );
  }

  if (!dorm) {
    return (
      <div className="rounded-2xl border border-line bg-surface p-4">
        <h1 className="text-lg font-semibold">ยังไม่มีหอพักในระบบ</h1>
        <p className="mt-2 text-base text-muted">
          สร้างหอพักก่อนจึงจะใช้งานเมนูของเจ้าของหอได้ หรือรันคำสั่ง seed ข้อมูลตัวอย่าง
        </p>
      </div>
    );
  }

  const overdueBills = bills.filter((b) => b.status === "overdue" && b.period === meterPeriod);
  const pendingSlips = slips.filter((s) => s.status === "pending");
  const todo: { key: string; title: string; detail: string; href: string; urgent: number }[] = [
    ...pendingSlips.map((s) => ({
      key: s.id,
      title: "สลิปรอตรวจ",
      detail: `${s.tenantName} · ${formatBaht(s.amount)}`,
      href: "/owner/payments",
      urgent: 1,
    })),
    ...overdueBills.map((b) => {
      const room = getRoom(b.roomId, rooms);
      return {
        key: b.id,
        title: "บิลเกินกำหนด",
        detail: `ห้อง ${room?.number ?? ""} · ${formatBaht(b.rent + b.water + b.electric + b.common)}`,
        href: "/owner/billing",
        urgent: 2,
      };
    }),
    ...contractEndingSoon.map((t) => ({
      key: t.id,
      title: "สัญญาใกล้หมด",
      detail: `${t.shortName} · หมด ${formatThaiDate(t.contractEnd)}`,
      href: `/owner/tenants`,
      urgent: 3,
    })),
  ].sort((a, b) => a.urgent - b.urgent);

  const stats = [
    { label: "อัตราเข้าพัก", value: `${occupancyRate}%` },
    {
      label: "รายได้เดือนนี้",
      value: formatBaht(monthRevenue),
      hint: `จากเป้า ${formatBaht(monthExpected)}`,
    },
    { label: "ยอดค้างชำระ", value: formatBaht(overdueOutstanding) },
    { label: "ห้องว่าง", value: `${vacantCount} ห้อง` },
  ];

  return (
    <div className="flex flex-col gap-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight">สวัสดี, {user?.name ?? "เจ้าของหอ"}</h1>
        <p className="mt-1 text-base text-muted">{dorm.name}</p>
        <p className="text-sm text-muted">ข้อมูล ณ วันที่ {formatThaiDate(today)}</p>
      </header>

      <section className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        {stats.map((stat) => (
          <div key={stat.label} className="rounded-2xl border border-line bg-surface p-4">
            <p className="text-sm text-muted">{stat.label}</p>
            <p className="mt-1 text-xl font-semibold tabular-nums">{stat.value}</p>
            {stat.hint ? <p className="mt-1 text-sm text-muted">{stat.hint}</p> : null}
          </div>
        ))}
      </section>

      <div className="grid gap-6 lg:grid-cols-2">
        <section className="rounded-2xl border border-line bg-surface p-4">
          <h2 className="mb-3 text-lg font-semibold">ต้องทำวันนี้</h2>
          {todo.length === 0 ? (
            <p className="text-muted">วันนี้ไม่มีงานค้างที่ต้องทำก่อน</p>
          ) : (
            <ul className="flex flex-col gap-2">
              {todo.map((item) => (
                <li key={item.key}>
                  <Link
                    href={item.href}
                    className="flex min-h-11 flex-col justify-center rounded-2xl border border-line bg-background px-3 py-2"
                  >
                    <span className="font-medium">{item.title}</span>
                    <span className="wrap-anywhere text-sm text-muted">{item.detail}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="rounded-2xl border border-line bg-surface p-4">
          <h2 className="mb-3 text-lg font-semibold">รายรับ 6 เดือนล่าสุด</h2>
          <RevenueChart data={seedRevenue} />
        </section>
      </div>

      <section className="flex flex-wrap gap-3">
        <Quick href="/owner/rooms" label="ผังห้อง" />
        <Quick href="/owner/billing" label="บิลค้าง" />
        <Quick href="/owner/payments" label="สลิปรอตรวจ" />
      </section>
    </div>
  );
}

function Quick({ href, label }: { href: string; label: string }) {
  return (
    <Link
      href={href}
      className="inline-flex min-h-11 items-center rounded-2xl border border-line bg-surface px-4 text-base font-medium"
    >
      {label}
    </Link>
  );
}
