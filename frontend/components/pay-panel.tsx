"use client";

import Image from "next/image";
import { useEffect, useState, type ChangeEvent, type FormEvent } from "react";
import { BillLines } from "@/components/bill-lines";
import { LiveStatusBadge } from "@/components/bill-actions";
import { submitMySlip, type ApiBill } from "@/lib/billing-api";
import { billItems, tenantEffectiveStatus } from "@/lib/billing-map";
import { satangToBaht } from "@/lib/owner-api";
import { formatBaht, formatThaiDateTime } from "@/lib/format";

const maxBytes = 5 * 1024 * 1024;

function isSlipImage(file: File) {
  return (
    ["image/jpeg", "image/png", "image/webp"].includes(file.type) ||
    /\.(jpe?g|png|webp)$/i.test(file.name)
  );
}

export function PayPanel({
  bill,
  qrSvg,
  reference,
  onSubmitted,
}: {
  bill: ApiBill;
  qrSvg: string | null;
  reference: string;
  onSubmitted: () => Promise<void>;
}) {
  const effective = tenantEffectiveStatus(bill);
  const [copied, setCopied] = useState(false);
  const [copyError, setCopyError] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [submittedAt, setSubmittedAt] = useState<string | null>(null);

  useEffect(() => {
    return () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl);
    };
  }, [previewUrl]);

  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 2000);
    return () => window.clearTimeout(timer);
  }, [copied]);

  async function copyReference() {
    try {
      await navigator.clipboard.writeText(reference);
      setCopied(true);
      setCopyError("");
    } catch {
      setCopyError("คัดลอกรหัสไม่สำเร็จ");
    }
  }

  function onSelect(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.target.files?.[0];
    event.target.value = "";
    if (!selected) return;
    if (!isSlipImage(selected)) {
      setError("ใช้ไฟล์รูป jpg, png หรือ webp");
      return;
    }
    if (selected.size > maxBytes) {
      setError("ไฟล์ต้องไม่เกิน 5 MB");
      return;
    }
    setError("");
    setFile(selected);
    setPreviewUrl((current) => {
      if (current) URL.revokeObjectURL(current);
      return URL.createObjectURL(selected);
    });
  }

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!file) {
      setError("เลือกไฟล์สลิปก่อนส่ง");
      return;
    }
    setSubmitting(true);
    setError("");
    try {
      await submitMySlip(bill.id, file);
      setFile(null);
      setPreviewUrl((current) => {
        if (current) URL.revokeObjectURL(current);
        return null;
      });
      setSubmittedAt(new Date().toISOString());
      await onSubmitted();
    } catch (err) {
      setError(err instanceof Error ? err.message : "ส่งสลิปไม่สำเร็จ");
    } finally {
      setSubmitting(false);
    }
  }

  const paid = effective === "paid";
  const waitingReview = effective === "pending_review";
  const latestSlip = bill.latest_slip;

  return (
    <div className="flex flex-col gap-6">
      <section className="rounded-3xl border border-line bg-surface p-5">
        <div className="flex items-center justify-between gap-3">
          <h2 className="text-base font-semibold">{bill.period}</h2>
          <LiveStatusBadge bill={bill} />
        </div>
        <BillLines items={billItems(bill)} />
        <p className="mt-4 text-right text-lg font-semibold tabular-nums">
          {formatBaht(satangToBaht(bill.total))}
        </p>
      </section>

      {paid ? (
        <section className="rounded-3xl border border-line bg-surface p-5">
          <p className="text-base font-medium text-accent-strong">
            ชำระเงินเรียบร้อยแล้ว
          </p>
          {bill.paid_at ? (
            <p className="mt-2 text-sm text-muted">อนุมัติเมื่อ {formatThaiDateTime(bill.paid_at)}</p>
          ) : null}
        </section>
      ) : waitingReview ? (
        <section className="rounded-3xl border border-warning bg-warning-bg p-5">
          <p className="text-base font-medium text-warning">รอเจ้าของหอตรวจสอบสลิป</p>
          {latestSlip?.transferred_at ? (
            <p className="mt-2 text-sm text-muted">
              ส่งเมื่อ {formatThaiDateTime(latestSlip.transferred_at)}
            </p>
          ) : null}
          <p className="mt-2 text-sm text-muted">
            หลังเจ้าของหออนุมัติ บิลจะเปลี่ยนเป็นชำระแล้ว
          </p>
        </section>
      ) : (
        <>
          <section className="rounded-3xl border border-line bg-surface p-5">
          <h2 className="text-base font-semibold">สแกนจ่ายผ่านพร้อมเพย์</h2>
          {qrSvg ? (
            <div className="mx-auto mt-4 w-52 rounded-2xl bg-white p-3">
              <QrImage svg={qrSvg} />
            </div>
          ) : (
            <p className="mt-3 text-sm text-muted" role="status">
              กำลังสร้างคิวอาร์…
            </p>
          )}
          <div className="mt-4 rounded-xl bg-background px-3 py-3">
            <p className="text-xs text-muted">รหัสอ้างอิง</p>
            <p className="mt-1 font-mono text-sm tracking-wide">{reference}</p>
          </div>
          <button
            type="button"
            onClick={() => {
              void copyReference();
            }}
            className="mt-3 flex min-h-11 w-full items-center justify-center rounded-2xl border border-line bg-white text-sm font-semibold"
          >
            {copied ? "คัดลอกแล้ว" : "คัดลอกรหัส"}
          </button>
          {copyError ? (
            <p role="alert" className="mt-2 text-center text-sm text-danger">
              {copyError}
            </p>
          ) : null}
        </section>

          {latestSlip?.status === "rejected" ? (
            <section className="rounded-3xl border border-danger bg-red-50 p-5" role="alert">
              <p className="text-base font-medium text-danger">
                สลิปไม่ผ่าน: {latestSlip.reject_reason ?? "ไม่ระบุเหตุผล"}
              </p>
              <p className="mt-2 text-sm text-muted">แนบสลิปใหม่แล้วส่งอีกครั้งได้</p>
            </section>
          ) : null}

          <section className="rounded-3xl border border-line bg-surface p-5">
            <h2 className="text-base font-semibold">แนบสลิปการโอน</h2>
            <form className="mt-4 flex flex-col gap-4" onSubmit={onSubmit}>
              <label className="flex min-h-11 cursor-pointer items-center justify-center rounded-2xl border border-dashed border-line bg-background px-4 text-base">
                {file ? file.name : "เลือกรูปสลิป (jpg, png, webp ไม่เกิน 5MB)"}
                <input type="file" accept="image/jpeg,image/png,image/webp" className="sr-only" onChange={onSelect} />
              </label>
              {previewUrl ? (
                <Image
                  src={previewUrl}
                  alt="ตัวอย่างสลิปที่เลือก"
                  width={1200}
                  height={1600}
                  unoptimized
                  className="mt-4 h-auto max-h-80 w-full rounded-xl bg-background object-contain"
                />
              ) : null}
              {error ? (
                <p className="text-sm text-danger" role="alert">
                  {error}
                </p>
              ) : null}
              {submittedAt ? (
                <p className="text-sm text-accent-strong" role="status">
                  ส่งสลิปแล้ว รอเจ้าของหอตรวจสอบ
                </p>
              ) : null}
              <button
                type="submit"
                disabled={submitting || !file}
                className="min-h-11 rounded-2xl bg-accent text-base font-semibold text-white disabled:opacity-60"
              >
                {submitting ? "กำลังส่ง…" : "ส่งสลิป"}
              </button>
            </form>
          </section>
        </>
      )}
    </div>
  );
}

function QrImage({ svg }: { svg: string }) {
  const safe = svg.includes("<svg") && !svg.toLowerCase().includes("<script") ? svg : "";
  if (!safe) return null;
  return <div className="qr-frame" dangerouslySetInnerHTML={{ __html: safe }} />;
}
