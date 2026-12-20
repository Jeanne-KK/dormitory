"use client";

import Link from "next/link";
import { useTenant } from "@/components/tenant/tenant-provider";
import { satangToBaht } from "@/lib/owner-api";
import { tenantEffectiveStatus } from "@/lib/billing-map";
import { formatBaht, formatThaiDate } from "@/lib/format";

export function DueCard() {
  const { bills, status } = useTenant();

  if (status === "loading") {
    return (
      <section className="rounded-3xl border border-line bg-surface p-5" role="status">
        <p className="text-sm text-muted">กำลังโหลดบิล…</p>
      </section>
    );
  }

  if (status === "error") {
    return (
      <section className="rounded-3xl border border-line bg-surface p-5" role="alert">
        <p className="text-sm text-danger">โหลดบิลไม่สำเร็จ ลองรีเฟรชหน้านี้อีกครั้ง</p>
      </section>
    );
  }

  const open = bills
    .filter((bill) => bill.status !== "paid")
    .map((bill) => ({ bill, status: tenantEffectiveStatus(bill) }))
    .sort((a, b) => a.bill.due_date.localeCompare(b.bill.due_date));
  const payable = open.find((item) => item.status === "unpaid" || item.status === "overdue");
  const pending = open.find((item) => item.status === "pending_review");
  const amount = open.reduce((sum, item) => sum + satangToBaht(item.bill.total), 0);
  const earliest = open[0];

  if (!earliest) {
    return (
      <section className="rounded-3xl border border-line bg-surface p-5">
        <p className="text-sm text-muted">ยอดที่ต้องจ่ายตอนนี้</p>
        <p className="mt-2 text-4xl font-semibold tracking-tight tabular-nums">0 บาท</p>
        <p className="mt-3 text-sm font-medium text-accent-strong">ชำระครบแล้ว</p>
      </section>
    );
  }

  const dueLabel =
    open.length === 1
      ? earliest.bill.period
      : `รวม ${open.length} บิลที่ยังไม่ยืนยัน`;
  const pendingOnly = !payable && pending;

  return (
    <section
      className={
        pendingOnly
          ? "rounded-3xl border border-line bg-warning-bg p-5"
          : "rounded-3xl bg-accent p-5 text-white shadow-sm"
      }
    >
      <div className="flex items-start justify-between gap-3">
        <p className={pendingOnly ? "text-sm text-muted" : "text-sm text-white/80"}>
          ยอดที่ต้องจ่ายตอนนี้
        </p>
        <span
          className={
            pendingOnly
              ? "rounded-full bg-white px-2.5 py-1 text-xs font-medium text-warning"
              : "rounded-full bg-white/15 px-2.5 py-1 text-xs font-medium text-white"
          }
        >
          {pendingOnly ? "รอตรวจสลิป" : "ค้างชำระ"}
        </span>
      </div>
      <p className="mt-3 text-4xl font-semibold tracking-tight tabular-nums">{formatBaht(amount)}</p>
      <p className={pendingOnly ? "mt-2 text-sm text-foreground" : "mt-2 text-sm text-white/85"}>
        {dueLabel}
      </p>
      <p className={pendingOnly ? "text-sm text-muted" : "text-sm text-white/75"}>
        กำหนดชำระ {formatThaiDate(earliest.bill.due_date)}
      </p>
      {payable ? (
        <Link
          href={`/pay/${payable.bill.id}`}
          className="mt-5 flex h-12 items-center justify-center rounded-2xl bg-white text-base font-semibold text-accent-strong"
        >
          จ่ายเลย
        </Link>
      ) : pending ? (
        <Link
          href={`/pay/${pending.bill.id}`}
          className="mt-5 flex h-12 items-center justify-center rounded-2xl bg-accent text-base font-semibold text-white"
        >
          ดูสถานะสลิป
        </Link>
      ) : null}
    </section>
  );
}
