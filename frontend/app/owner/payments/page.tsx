"use client";

import { useState } from "react";
import { OwnerModal } from "@/components/owner/owner-modal";
import { SlipCard } from "@/components/owner/slip-card";
import { useOwner } from "@/components/owner/owner-provider";
import type { SlipStatus } from "@/lib/owner-data";
import { useAuth } from "@/components/auth-provider";
import { Permission, hasPermission } from "@/lib/permissions.ts";

const tabs: { id: SlipStatus; label: string }[] = [
  { id: "pending", label: "รอตรวจ" },
  { id: "approved", label: "ตรวจแล้ว" },
  { id: "rejected", label: "ไม่ผ่าน" },
];

const rejectReasons = ["ยอดไม่ตรง", "สลิปซ้ำ", "อ่านไม่ออก"];

export default function OwnerPaymentsPage() {
  const { user } = useAuth();
  const canReviewSlips = hasPermission(user, Permission.SlipsReview);
  const { slips, approveSlip, rejectSlip, loadStatus } = useOwner();
  const [tab, setTab] = useState<SlipStatus>("pending");
  const [rejectTarget, setRejectTarget] = useState<string | null>(null);
  const [reason, setReason] = useState(rejectReasons[0]!);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const list = slips.filter((s) => s.status === tab);

  const onApprove = async (slipId: string) => {
    setBusy(true);
    setError("");
    try {
      await approveSlip(slipId);
    } catch (err) {
      setError(err instanceof Error ? err.message : "อนุมัติไม่สำเร็จ");
    } finally {
      setBusy(false);
    }
  };

  const onReject = async () => {
    if (!rejectTarget) return;
    setBusy(true);
    setError("");
    try {
      await rejectSlip(rejectTarget, reason);
      setRejectTarget(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "บันทึกไม่สำเร็จ");
    } finally {
      setBusy(false);
    }
  };

  if (loadStatus === "loading") {
    return (
      <p className="text-base text-muted" role="status">
        กำลังโหลดสลิป…
      </p>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <header>
        <h1 className="text-2xl font-semibold">ตรวจสลิป</h1>
        <p className="text-base text-muted">เปรียบเทียบยอดในสลิปกับยอดบิลก่อนอนุมัติ</p>
      </header>

      <div role="tablist" aria-label="สถานะสลิป" className="flex flex-wrap gap-2">
        {tabs.map((item) => (
          <button
            key={item.id}
            type="button"
            role="tab"
            aria-selected={tab === item.id}
            onClick={() => setTab(item.id)}
            className={`min-h-11 rounded-2xl px-4 text-base ${
              tab === item.id ? "bg-owner-primary font-semibold text-white" : "border border-line bg-surface"
            }`}
          >
            {item.label}
          </button>
        ))}
      </div>

      {error ? (
        <p className="text-sm text-danger" role="alert">
          {error}
        </p>
      ) : null}

      {list.length === 0 ? (
        <p className="rounded-2xl border border-line bg-surface px-4 py-8 text-center text-muted">
          {tab === "pending"
            ? "ยังไม่มีสลิปรอตรวจ"
            : tab === "approved"
              ? "ยังไม่มีสลิปที่ตรวจแล้ว"
              : "ยังไม่มีสลิปที่ไม่ผ่าน"}
        </p>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {list.map((slip) => (
            <SlipCard
              key={slip.id}
              slip={slip}
              actions={
                slip.status === "pending" && canReviewSlips ? (
                  <>
                    <button
                      type="button"
                      disabled={busy}
                      className="min-h-11 rounded-2xl bg-owner-primary font-semibold text-white disabled:opacity-60"
                      onClick={() => {
                        void onApprove(slip.id);
                      }}
                    >
                      อนุมัติ
                    </button>
                    <button
                      type="button"
                      disabled={busy}
                      className="min-h-11 rounded-2xl border border-line bg-background font-semibold disabled:opacity-60"
                      onClick={() => setRejectTarget(slip.id)}
                    >
                      ไม่ผ่าน
                    </button>
                  </>
                ) : slip.rejectReason ? (
                  <p className="text-sm text-muted">เหตุผล: {slip.rejectReason}</p>
                ) : null
              }
            />
          ))}
        </div>
      )}

      <OwnerModal
        open={rejectTarget !== null}
        title="ไม่ผ่านสลิป"
        onClose={() => setRejectTarget(null)}
        footer={
          <button
            type="button"
            disabled={busy}
            className="flex min-h-11 w-full items-center justify-center rounded-2xl bg-danger font-semibold text-white disabled:opacity-60"
            onClick={() => {
              void onReject();
            }}
          >
            ยืนยันไม่ผ่าน
          </button>
        }
      >
        <p className="mb-3 text-base">เลือกเหตุผลก่อนยืนยัน</p>
        <ul className="flex flex-col gap-2">
          {rejectReasons.map((item) => (
            <li key={item}>
              <label className="flex min-h-11 items-center gap-3 text-base">
                <input
                  type="radio"
                  name="reject-reason"
                  checked={reason === item}
                  onChange={() => setReason(item)}
                />
                {item}
              </label>
            </li>
          ))}
        </ul>
      </OwnerModal>
    </div>
  );
}
