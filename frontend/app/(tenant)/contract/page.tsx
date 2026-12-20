"use client";

import { useEffect, useState } from "react";
import { PageHeader } from "@/components/page-header";
import { satangToBaht } from "@/lib/owner-api";
import { ApiError } from "@/lib/api-errors";
import { fetchMyContract, type ApiMyContract } from "@/lib/contract-api";
import { formatBaht, formatThaiDate } from "@/lib/format";

export default function ContractPage() {
  const [status, setStatus] = useState<"loading" | "ready" | "error" | "none">("loading");
  const [data, setData] = useState<ApiMyContract | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    async function run() {
      try {
        const result = await fetchMyContract();
        if (!cancelled) {
          setData(result);
          setStatus("ready");
        }
      } catch (err) {
        if (cancelled) return;
        if (err instanceof ApiError && (err.status === 404 || err.code === "not_found")) {
          setStatus("none");
          return;
        }
        setError(err instanceof Error ? err.message : "โหลดสัญญาไม่สำเร็จ");
        setStatus("error");
      }
    }
    void run();
    return () => {
      cancelled = true;
    };
  }, []);

  if (status === "loading") {
    return (
      <>
        <PageHeader title="สัญญาเช่า" backHref="/dorm" backLabel="หอพัก" />
        <p className="text-base text-muted" role="status">
          กำลังโหลดสัญญา…
        </p>
      </>
    );
  }

  if (status === "error") {
    return (
      <>
        <PageHeader title="สัญญาเช่า" backHref="/dorm" backLabel="หอพัก" />
        <p className="rounded-2xl border border-line bg-surface px-4 py-3 text-sm text-danger" role="alert">
          {error}
        </p>
      </>
    );
  }

  if (status === "none" || !data) {
    return (
      <>
        <PageHeader title="สัญญาเช่า" backHref="/dorm" backLabel="หอพัก" />
        <p className="rounded-2xl border border-line bg-surface px-4 py-6 text-center text-muted">
          ยังไม่มีสัญญาเช่าที่ผูกกับบัญชีนี้ โปรดติดต่อเจ้าของหอพัก
        </p>
      </>
    );
  }

  const { contract, dorm, room, settings } = data;
  const rows = [
    { label: "ผู้เช่า", value: contract.name },
    { label: "หอพัก", value: dorm.name },
    { label: "อาคาร", value: room.building_label || room.building_code },
    { label: "ห้อง", value: room.number },
    { label: "ค่าเช่า", value: formatBaht(satangToBaht(room.rent)) },
    { label: "มัดจำ", value: formatBaht(satangToBaht(contract.deposit)) },
    { label: "วันเริ่มสัญญา", value: formatThaiDate(contract.start_date) },
    { label: "วันสิ้นสุดสัญญา", value: formatThaiDate(contract.end_date) },
    { label: "แจ้งย้ายออกล่วงหน้า", value: `${settings.notice_days} วัน` },
  ];
  const terms = settings.contract_terms
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);

  return (
    <>
      <PageHeader title="สัญญาเช่า" backHref="/dorm" backLabel="หอพัก" />
      <dl className="overflow-hidden rounded-2xl border border-line bg-surface">
        {rows.map((row) => (
          <div
            key={row.label}
            className="flex items-baseline justify-between gap-4 border-b border-line px-4 py-3 last:border-b-0"
          >
            <dt className="text-sm text-muted">{row.label}</dt>
            <dd className="text-right font-medium">{row.value}</dd>
          </div>
        ))}
      </dl>
      {terms.length > 0 ? (
        <section className="mt-5">
          <h2 className="mb-3 text-base font-semibold">เงื่อนไขหลัก</h2>
          <ul className="flex flex-col gap-2">
            {terms.map((term) => (
              <li key={term} className="rounded-2xl border border-line bg-surface px-4 py-3 text-sm leading-6">
                {term}
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </>
  );
}
