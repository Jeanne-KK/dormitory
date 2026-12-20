"use client";

import Link from "next/link";
import { useState, useSyncExternalStore, type FormEvent } from "react";
import { submitMoveOut, useMoveOut } from "@/lib/demo-store";
import { addDays, formatBaht, formatThaiDate, formatThaiDateTime, toInputDate } from "@/lib/format";
import { contract, moveOutReasons } from "@/lib/mock-data";

function subscribeToClient() {
  return () => {};
}

export function MoveOutBanner() {
  const moveOut = useMoveOut();
  if (!moveOut) return null;

  return (
    <p className="rounded-2xl bg-ok-bg px-4 py-3 text-sm leading-6 text-accent-strong">
      แจ้งย้ายออกวันที่ {formatThaiDate(moveOut.date)} แล้ว
    </p>
  );
}

export function MoveOutForm() {
  const moveOut = useMoveOut();
  const isClient = useSyncExternalStore(subscribeToClient, () => true, () => false);
  const minDate = isClient ? toInputDate(addDays(contract.noticeDays)) : null;
  const [date, setDate] = useState("");
  const [reason, setReason] = useState("");
  const [note, setNote] = useState("");
  const [error, setError] = useState("");

  if (moveOut) {
    const reasonLabel =
      moveOutReasons.find((item) => item.value === moveOut.reason)?.label ?? moveOut.reason;

    return (
      <section role="status" className="flex flex-col gap-4">
        <div className="rounded-2xl border border-line bg-surface px-4 py-4">
          <h2 className="text-lg font-semibold">รับคำแจ้งย้ายออกแล้ว</h2>
          <dl className="mt-4 flex flex-col">
            <div className="flex items-baseline justify-between gap-4 border-b border-line py-3">
              <dt className="text-sm text-muted">วันที่ย้ายออก</dt>
              <dd className="text-right font-medium">{formatThaiDate(moveOut.date)}</dd>
            </div>
            <div className="flex items-baseline justify-between gap-4 border-b border-line py-3">
              <dt className="text-sm text-muted">เหตุผล</dt>
              <dd className="text-right font-medium">{reasonLabel}</dd>
            </div>
            {moveOut.note ? (
              <div className="border-b border-line py-3">
                <dt className="text-sm text-muted">รายละเอียด</dt>
                <dd className="mt-1 leading-6">{moveOut.note}</dd>
              </div>
            ) : null}
            <div className="flex items-baseline justify-between gap-4 py-3">
              <dt className="text-sm text-muted">ส่งเมื่อ</dt>
              <dd className="text-right font-medium">{formatThaiDateTime(moveOut.submittedAt)}</dd>
            </div>
          </dl>
        </div>
        <p className="rounded-2xl bg-warning-bg px-4 py-3 text-sm leading-6">
          มัดจำ {formatBaht(contract.deposit)} จะคืนหลังตรวจสภาพห้อง ตามเงื่อนไขในสัญญา
        </p>
        <Link
          href="/contract"
          className="inline-flex min-h-11 items-center text-sm font-medium text-accent"
        >
          ดูสัญญา
        </Link>
        <Link
          href="/"
          className="flex h-12 items-center justify-center rounded-2xl bg-accent text-base font-semibold text-white"
        >
          กลับหน้าแรก
        </Link>
      </section>
    );
  }

  function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!minDate || !date || date < minDate) {
      setError(
        minDate
          ? `เลือกวันที่ย้ายออกตั้งแต่ ${formatThaiDate(minDate)} เป็นต้นไป`
          : "รอสักครู่แล้วเลือกวันที่ย้ายออกอีกครั้ง",
      );
      return;
    }
    if (!reason) {
      setError("เลือกเหตุผลที่ย้ายออก");
      return;
    }
    try {
      submitMoveOut({
        date,
        reason,
        note: note.trim(),
        submittedAt: new Date().toISOString(),
      });
      setError("");
    } catch {
      setError("บันทึกคำแจ้งในเบราว์เซอร์ไม่สำเร็จ ลองอีกครั้ง");
    }
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4">
      <p className="rounded-2xl bg-background px-4 py-3 text-sm leading-6">
        {minDate
          ? `วันที่ย้ายได้เร็วสุดคือ ${formatThaiDate(minDate)}`
          : `ต้องแจ้งล่วงหน้า ${contract.noticeDays} วัน`}
      </p>
      <label className="block">
        <span className="mb-1.5 block text-sm font-medium">วันที่ย้ายออก</span>
        <input
          type="date"
          required
          min={minDate ?? undefined}
          value={date}
          onChange={(event) => setDate(event.target.value)}
          className="h-12 w-full rounded-xl border border-line bg-surface px-3 text-base"
        />
      </label>
      <label className="block">
        <span className="mb-1.5 block text-sm font-medium">เหตุผล</span>
        <select
          required
          value={reason}
          onChange={(event) => setReason(event.target.value)}
          className="h-12 w-full rounded-xl border border-line bg-surface px-3 text-base"
        >
          <option value="">เลือกเหตุผล</option>
          {moveOutReasons.map((item) => (
            <option key={item.value} value={item.value}>
              {item.label}
            </option>
          ))}
        </select>
      </label>
      <label className="block">
        <span className="mb-1.5 block text-sm font-medium">รายละเอียดเพิ่มเติม</span>
        <textarea
          value={note}
          onChange={(event) => setNote(event.target.value)}
          rows={4}
          maxLength={500}
          placeholder="เช่น จะย้ายในตอนเช้า และขอรับมัดจำหลังตรวจห้อง"
          className="w-full rounded-xl border border-line bg-surface px-3 py-3 text-base leading-6"
        />
      </label>
      {error ? (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      ) : null}
      <button
        type="submit"
        className="flex h-12 items-center justify-center rounded-2xl bg-accent text-base font-semibold text-white transition-colors hover:bg-accent-strong"
      >
        ส่งคำแจ้ง
      </button>
    </form>
  );
}
