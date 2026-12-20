"use client";

import Link from "next/link";
import { IconChevron } from "@/components/icons";
import { StatusBadge } from "@/components/status-badge";
import { useTenant } from "@/components/tenant/tenant-provider";
import { satangToBaht } from "@/lib/owner-api";
import { tenantEffectiveStatus } from "@/lib/billing-map";
import { formatBaht, formatThaiDate } from "@/lib/format";

export function RecentRent() {
  const { bills, status } = useTenant();

  if (status === "loading" || status === "error") return null;

  const recentBills = [...bills]
    .sort((a, b) => b.period.localeCompare(a.period) || b.id - a.id)
    .slice(0, 3);

  if (recentBills.length === 0) return null;

  return (
    <section>
      <div className="mb-3 flex items-center justify-between gap-3">
        <h2 className="text-base font-semibold">ค่าเช่า 3 เดือนล่าสุด</h2>
        <Link href="/bills" className="text-sm font-medium text-accent">
          ดูทั้งหมด
        </Link>
      </div>
      <ul className="flex flex-col gap-3">
        {recentBills.map((bill) => {
          const billStatus = tenantEffectiveStatus(bill);
          const meta =
            billStatus === "paid"
              ? bill.paid_at
                ? `ชำระเมื่อ ${formatThaiDate(bill.paid_at)}`
                : "ชำระแล้ว"
              : `กำหนด ${formatThaiDate(bill.due_date)}`;

          return (
            <li key={bill.id}>
              <Link
                href={`/bills/${bill.id}`}
                className="flex min-h-16 items-center justify-between gap-3 rounded-2xl border border-line bg-surface px-4 py-3 transition-colors hover:bg-white"
              >
                <span>
                  <span className="block font-medium">{bill.period}</span>
                  <span className="mt-1 block text-sm text-muted">
                    {`ค่าเช่า ${formatBaht(satangToBaht(bill.rent))} · `}
                    {meta}
                  </span>
                </span>
                <span className="flex items-center gap-2">
                  <span className="text-right">
                    <span className="block font-semibold tabular-nums">
                      {formatBaht(satangToBaht(bill.total))}
                    </span>
                    <span className="mt-1 block">
                      <StatusBadge status={billStatus} />
                    </span>
                  </span>
                  <IconChevron className="h-5 w-5 shrink-0 text-muted" />
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
