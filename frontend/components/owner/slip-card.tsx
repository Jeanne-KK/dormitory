"use client";

import { useEffect, useState } from "react";
import { useOwner } from "@/components/owner/owner-provider";
import type { PaymentSlip } from "@/lib/owner-data";
import { fetchSlipImage } from "@/lib/billing-api";
import { formatBaht, formatThaiDateTime } from "@/lib/format";

function SlipImage({ dormId, slipId }: { dormId: number; slipId: string }) {
  const [url, setUrl] = useState<string | null>(null);
  const [error, setError] = useState(false);

  useEffect(() => {
    let cancelled = false;
    let objectUrl: string | null = null;
    async function run() {
      try {
        const blob = await fetchSlipImage(dormId, Number(slipId));
        if (cancelled) return;
        objectUrl = URL.createObjectURL(blob);
        setUrl(objectUrl);
      } catch {
        if (!cancelled) setError(true);
      }
    }
    void run();
    return () => {
      cancelled = true;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [dormId, slipId]);

  if (error) {
    return (
      <div className="flex h-40 w-full items-center justify-center rounded-xl border border-line bg-white text-sm text-muted">
        เปิดรูปสลิปไม่ได้
      </div>
    );
  }
  if (!url) {
    return (
      <div className="flex h-40 w-full items-center justify-center rounded-xl border border-line bg-white text-sm text-muted" role="status">
        กำลังโหลดรูป…
      </div>
    );
  }
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={url} alt="สลิปการโอนเงิน" className="h-40 w-full rounded-xl border border-line bg-white object-contain" />
  );
}

export function SlipCard({
  slip,
  actions,
}: {
  slip: PaymentSlip;
  actions?: React.ReactNode;
}) {
  const { dorm } = useOwner();
  const matches = slip.amount === slip.billAmount;

  return (
    <article className="rounded-2xl border border-line bg-surface p-4">
      {dorm ? <SlipImage dormId={dorm.id} slipId={slip.id} /> : null}
      <dl className="mt-3 grid gap-2 text-base">
        <div className="flex justify-between gap-2">
          <dt className="text-muted">ห้อง</dt>
          <dd>{slip.roomCode ?? slip.roomId}</dd>
        </div>
        <div className="flex justify-between gap-2">
          <dt className="text-muted">ผู้เช่า</dt>
          <dd className="wrap-anywhere text-right">{slip.tenantName}</dd>
        </div>
        <div className="flex justify-between gap-2">
          <dt className="text-muted">ยอดในสลิป</dt>
          <dd className="font-semibold tabular-nums">{formatBaht(slip.amount)}</dd>
        </div>
        <div className="flex justify-between gap-2">
          <dt className="text-muted">ยอดบิล</dt>
          <dd className="tabular-nums">{formatBaht(slip.billAmount)}</dd>
        </div>
        <div className="flex justify-between gap-2">
          <dt className="text-muted">เวลาโอน</dt>
          <dd className="text-right">{formatThaiDateTime(slip.transferredAt)}</dd>
        </div>
      </dl>
      <p
        className={`mt-2 text-sm font-medium ${matches ? "text-room-occupied" : "text-danger"}`}
      >
        {matches ? "ยอดตรงกับบิล" : "ยอดไม่ตรงกับบิล"}
      </p>
      {actions ? <div className="mt-4 flex flex-col gap-2">{actions}</div> : null}
    </article>
  );
}
