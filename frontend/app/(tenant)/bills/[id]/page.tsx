"use client";

import { Suspense, use, useState } from "react";
import { notFound } from "next/navigation";
import { BillActions, LiveStatusBadge } from "@/components/bill-actions";
import { BillLines } from "@/components/bill-lines";
import { PageHeader } from "@/components/page-header";
import { useTenant } from "@/components/tenant/tenant-provider";
import { billItems, tenantEffectiveStatus } from "@/lib/billing-map";
import { formatThaiDate } from "@/lib/format";

export default function BillDetailPage({ params }: { params: Promise<{ id: string }> }) {
  return (
    <Suspense fallback={<p className="text-sm text-muted">กำลังโหลดบิล...</p>}>
      <BillDetail params={params} />
    </Suspense>
  );
}

function BillDetail({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const { bills, status } = useTenant();
  const [expanded, setExpanded] = useState(false);

  const bill = bills.find((item) => String(item.id) === id);
  if (status === "ready" && !bill) notFound();

  if (status === "loading" || !bill) {
    return (
      <>
        <PageHeader title="บิล" backHref="/bills" backLabel="บิล" />
        <p className="text-sm text-muted" role="status">
          กำลังโหลดบิล…
        </p>
      </>
    );
  }

  const effective = tenantEffectiveStatus(bill);

  return (
    <>
      <PageHeader title={bill.period} backHref="/bills" backLabel="บิล" />
      <div className="mb-4 flex items-center justify-between gap-3">
        <p className="text-sm text-muted">กำหนดชำระ {formatThaiDate(bill.due_date)}</p>
        <LiveStatusBadge bill={bill} />
      </div>
      <BillLines items={billItems(bill)} />
      {bill.latest_slip && effective !== "paid" ? (
        <section className="mt-5 rounded-2xl border border-line bg-surface p-4">
          <h2 className="text-base font-semibold">สลิปล่าสุด</h2>
          <p className="mt-2 text-sm text-muted">
            {bill.latest_slip.status === "pending" && "รอเจ้าของหอตรวจสอบ"}
            {bill.latest_slip.status === "rejected" &&
              `ไม่ผ่าน: ${bill.latest_slip.reject_reason ?? "ไม่ระบุเหตุผล"}`}
            {bill.latest_slip.status === "approved" && "อนุมัติแล้ว"}
          </p>
        </section>
      ) : null}
      <button
        type="button"
        className="mt-3 self-start text-sm font-medium text-accent"
        onClick={() => setExpanded((v) => !v)}
        aria-expanded={expanded}
      >
        {expanded ? "ซ่อนรายละเอียด" : "ดูรายละเอียดหน่วย"}
      </button>
      {expanded ? (
        <dl className="mt-2 grid gap-2 rounded-2xl border border-line bg-surface p-4 text-sm">
          <div className="flex justify-between">
            <dt className="text-muted">ห้อง</dt>
            <dd>{bill.room_code}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">หน่วยน้ำ</dt>
            <dd className="tabular-nums">{bill.water_units}</dd>
          </div>
          <div className="flex justify-between">
            <dt className="text-muted">หน่วยไฟ</dt>
            <dd className="tabular-nums">{bill.electric_units}</dd>
          </div>
        </dl>
      ) : null}
      <div className="mt-5">
        <BillActions bill={bill} />
      </div>
    </>
  );
}
