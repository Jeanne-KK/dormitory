"use client";

import Link from "next/link";
import { StatusBadge } from "@/components/status-badge";
import { tenantEffectiveStatus } from "@/lib/billing-map";
import { formatThaiDateTime } from "@/lib/format";
import type { ApiBill } from "@/lib/billing-api";

export function LiveStatusBadge({ bill }: { bill: ApiBill }) {
  return <StatusBadge status={tenantEffectiveStatus(bill)} />;
}

export function BillActions({ bill }: { bill: ApiBill }) {
  const status = tenantEffectiveStatus(bill);

  if (status === "paid") {
    return (
      <p className="text-sm text-muted">
        {bill.paid_at ? `ชำระเมื่อ ${formatThaiDateTime(bill.paid_at)} · สลิป` : "ชำระแล้ว"}
      </p>
    );
  }

  return (
    <Link
      href={`/pay/${bill.id}`}
      className="flex h-12 items-center justify-center rounded-2xl bg-accent text-base font-semibold text-white transition-colors hover:bg-accent-strong"
    >
      {status === "pending_review" ? "ดูสถานะสลิป" : "จ่ายบิลนี้"}
    </Link>
  );
}
