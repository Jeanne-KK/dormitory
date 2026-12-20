"use client";

import { Suspense, use, useEffect, useState } from "react";
import { notFound } from "next/navigation";
import { PageHeader } from "@/components/page-header";
import { PayPanel } from "@/components/pay-panel";
import { useTenant } from "@/components/tenant/tenant-provider";
import { satangToBaht } from "@/lib/owner-api";
import { buildPromptPayPayload } from "@/lib/promptpay";
import { billQrSvg } from "@/lib/qr";

export default function PayPage({ params }: { params: Promise<{ id: string }> }) {
  return (
    <Suspense fallback={<p className="text-sm text-muted">กำลังโหลดบิล...</p>}>
      <PayContent params={params} />
    </Suspense>
  );
}

function PayContent({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const { bills, contract, reload, status } = useTenant();
  const [qrSvg, setQrSvg] = useState<string | null>(null);

  const bill = bills.find((item) => String(item.id) === id);
  if (status === "ready" && !bill) notFound();

  const promptPayId = contract?.settings.promptpay_id ?? "";
  const totalBaht = bill ? satangToBaht(bill.total) : null;

  useEffect(() => {
    let cancelled = false;
    async function run() {
      const shouldRender =
        Boolean(bill) && bill?.status !== "paid" && Boolean(promptPayId) && totalBaht !== null;
      const svg =
        shouldRender && totalBaht !== null
          ? await billQrSvg(buildPromptPayPayload(promptPayId, totalBaht))
          : null;
      if (!cancelled) setQrSvg(svg);
    }
    void run();
    return () => {
      cancelled = true;
    };
  }, [bill, promptPayId, totalBaht]);

  if (!bill || status === "loading") {
    return (
      <>
        <PageHeader title="ชำระเงิน" backHref="/bills" backLabel="บิล" />
        <p className="text-sm text-muted" role="status">
          กำลังโหลดบิล…
        </p>
      </>
    );
  }

  const reference = `${contract?.dorm.short_name ?? "DORMI"}-${bill.room_code}-${bill.period.replace("-", "")}`;

  return (
    <>
      <PageHeader title="ชำระเงิน" backHref={`/bills/${bill.id}`} backLabel="บิล" />
      <PayPanel bill={bill} qrSvg={qrSvg} reference={reference} onSubmitted={reload} />
    </>
  );
}
