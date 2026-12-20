"use client";

import { useOwner } from "@/components/owner/owner-provider";
import { seedRevenue } from "@/lib/owner-data";
import { formatBaht } from "@/lib/format";
import { RevenueChart } from "@/components/owner/revenue-chart";

export default function OwnerReportsPage() {
  const { overdueOutstanding, occupancyRate, bills } = useOwner();
  const expense = 28500;
  const latest = seedRevenue[seedRevenue.length - 1]!;

  return (
    <div className="flex flex-col gap-6">
      <header>
        <h1 className="text-2xl font-semibold">รายงาน</h1>
        <p className="text-base text-muted">สรุปรายรับ ลูกหนี้ และอัตราเข้าพัก</p>
      </header>

      <div className="grid gap-4 sm:grid-cols-3">
        <Card title="รายรับเดือนนี้ (ตัวอย่าง)" value={formatBaht(latest.amount)} />
        <Card title="ลูกหนี้ค้างชำระ" value={formatBaht(overdueOutstanding)} />
        <Card title="อัตราเข้าพัก" value={`${occupancyRate}%`} />
      </div>

      <section className="rounded-2xl border border-line bg-surface p-4">
        <h2 className="mb-2 text-lg font-semibold">รายรับ-รายจ่าย</h2>
        <p className="mb-4 text-base text-muted">
          รายจ่ายประจำเดือนประมาณ {formatBaht(expense)} (ค่าน้ำส่วนกลาง ค่าซ่อม เงินเดือนพนักงาน)
        </p>
        <RevenueChart data={seedRevenue} />
      </section>

      <section className="rounded-2xl border border-line bg-surface p-4">
        <h2 className="mb-2 text-lg font-semibold">บิลค้างชำระ ({bills.filter((b) => b.status === "overdue").length})</h2>
        <p className="text-base text-muted">ใช้ข้อมูลจากหน้าออกบิลและตรวจสลิป</p>
      </section>

      <button
        type="button"
        className="min-h-11 self-start rounded-2xl border border-line bg-surface px-5 text-base font-semibold"
        onClick={() => window.alert("นี่เป็นปุ่มจำลอง ยังไม่ได้สร้างไฟล์ส่งออก")}
      >
        ส่งออกรายงาน (จำลอง)
      </button>
    </div>
  );
}

function Card({ title, value }: { title: string; value: string }) {
  return (
    <div className="rounded-2xl border border-line bg-surface p-4">
      <p className="text-sm text-muted">{title}</p>
      <p className="mt-1 text-xl font-semibold tabular-nums">{value}</p>
    </div>
  );
}