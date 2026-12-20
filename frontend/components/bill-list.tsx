"use client";

import Link from "next/link";
import { IconChevron } from "@/components/icons";
import { StatusBadge } from "@/components/status-badge";
import { useTenant } from "@/components/tenant/tenant-provider";
import { satangToBaht } from "@/lib/owner-api";
import { tenantEffectiveStatus } from "@/lib/billing-map";
import { formatBaht, formatThaiDate } from "@/lib/format";
import type { ApiBill } from "@/lib/billing-api";

function BillCard({ bill }: { bill: ApiBill }) {
  const status = tenantEffectiveStatus(bill);
  const meta =
    status === "paid"
      ? bill.paid_at
        ? `ชำระเมื่อ ${formatThaiDate(bill.paid_at)}`
        : "ชำระแล้ว"
      : `กำหนด ${formatThaiDate(bill.due_date)}`;

  return (
    <li>
      <Link
        href={`/bills/${bill.id}`}
        className="flex min-h-16 items-center justify-between gap-3 rounded-2xl border border-line bg-surface px-4 py-3 transition-colors hover:bg-white"
      >
        <span>
          <span className="block font-medium">{bill.period}</span>
          <span className="mt-1 block text-sm text-muted">{meta}</span>
        </span>
        <span className="flex items-center gap-2">
          <span className="text-right">
            <span className="block font-semibold tabular-nums">
              {formatBaht(satangToBaht(bill.total))}
            </span>
            <span className="mt-1 block">
              <StatusBadge status={status} />
            </span>
          </span>
          <IconChevron className="h-5 w-5 shrink-0 text-muted" />
        </span>
      </Link>
    </li>
  );
}

export function BillList() {
  const { bills, status } = useTenant();

  if (status === "loading") {
    return (
      <p className="text-base text-muted" role="status">
        กำลังโหลดบิล…
      </p>
    );
  }

  if (status === "error") {
    return (
      <p className="rounded-2xl border border-line bg-surface px-4 py-3 text-sm text-danger" role="alert">
        โหลดบิลไม่สำเร็จ ลองรีเฟรชหน้านี้อีกครั้ง
      </p>
    );
  }

  const open = bills.filter((bill) => bill.status !== "paid");
  const history = bills.filter((bill) => bill.status === "paid");

  return (
    <div className="flex flex-col gap-8">
      <section>
        <h2 className="mb-3 text-base font-semibold">บิลที่ต้องจ่าย</h2>
        {open.length === 0 ? (
          <p className="rounded-2xl border border-dashed border-line px-4 py-6 text-center text-sm text-muted">
            ไม่มีบิลค้างชำระ
          </p>
        ) : (
          <ul className="flex flex-col gap-3">
            {open.map((bill) => (
              <BillCard key={bill.id} bill={bill} />
            ))}
          </ul>
        )}
      </section>
      <section>
        <h2 className="mb-3 text-base font-semibold">ประวัติการชำระ</h2>
        {history.length === 0 ? (
          <p className="rounded-2xl border border-dashed border-line px-4 py-6 text-center text-sm text-muted">
            ยังไม่มีประวัติการชำระ
          </p>
        ) : (
          <ul className="flex flex-col gap-3">
            {history.map((bill) => (
              <BillCard key={bill.id} bill={bill} />
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
