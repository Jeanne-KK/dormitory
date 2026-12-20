"use client";

import { useMemo, useState } from "react";
import { OwnerModal } from "@/components/owner/owner-modal";
import { useOwner, type IssueBillsResult } from "@/components/owner/owner-provider";
import { formatPeriodLabel } from "@/lib/billing-map";
import { formatBaht, formatThaiDate } from "@/lib/format";
import { useAuth } from "@/components/auth-provider";
import { Permission, hasPermission } from "@/lib/permissions.ts";

function defaultSelectedRooms(
  rooms: { id: string; tenantId: string | null; building: string }[],
  meterRecorded: Record<string, boolean>,
  building: string | "all",
) {
  const next: Record<string, boolean> = {};
  for (const room of rooms) {
    if (!room.tenantId) continue;
    if (!meterRecorded[room.id]) continue;
    if (building !== "all" && room.building !== building) continue;
    next[room.id] = true;
  }
  return next;
}

const skipReasonLabels: Record<string, string> = {
  no_active_contract: "ไม่มีสัญญาที่ยังไม่จบ",
  meter_not_recorded: "ยังไม่ได้จดมิเตอร์",
  bill_already_exists: "ออกบิลงวดนี้ไปแล้ว",
};

function billStatusLabel(status: string) {
  const map: Record<string, string> = {
    draft: "ยังไม่ออก",
    issued: "รอชำระ",
    pending_slip: "รอตรวจสลิป",
    paid: "ชำระแล้ว",
    overdue: "เกินกำหนด",
  };
  return map[status] ?? status;
}

export default function OwnerBillingPage() {
  const { user } = useAuth();
  const canIssueBills = hasPermission(user, Permission.BillsIssue);
  const {
    filteredRooms,
    buildings,
    previewBillForRoom,
    meterRecorded,
    issueBills,
    bills,
    meterPeriod,
    loadStatus,
  } = useOwner();
  const [building, setBuilding] = useState<string | "all">("all");
  const [selected, setSelected] = useState<Record<string, boolean>>(() =>
    defaultSelectedRooms(filteredRooms, meterRecorded, building),
  );
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [issuing, setIssuing] = useState(false);
  const [result, setResult] = useState<IssueBillsResult | null>(null);
  const [error, setError] = useState("");

  const [selectionInputs, setSelectionInputs] = useState({ building, filteredRooms, meterRecorded });
  if (
    selectionInputs.building !== building ||
    selectionInputs.filteredRooms !== filteredRooms ||
    selectionInputs.meterRecorded !== meterRecorded
  ) {
    setSelectionInputs({ building, filteredRooms, meterRecorded });
    setSelected(defaultSelectedRooms(filteredRooms, meterRecorded, building));
  }

  const rows = useMemo(() => {
    const list = filteredRooms.filter((r) => r.tenantId);
    return list
      .filter((r) => (building === "all" ? true : r.building === building))
      .map((room) => {
        const preview = previewBillForRoom(room.id);
        const recorded = meterRecorded[room.id];
        const issued = bills.some((b) => b.roomId === room.id && b.period === meterPeriod);
        return { room, preview, recorded, issued };
      });
  }, [building, bills, filteredRooms, meterRecorded, meterPeriod, previewBillForRoom]);

  const selectable = rows.filter((r) => r.recorded && r.preview && !r.issued);
  const allSelected = selectable.every((r) => selected[r.room.id]);

  const toggleAll = () => {
    if (allSelected) {
      setSelected({});
      return;
    }
    const next: Record<string, boolean> = {};
    for (const row of selectable) next[row.room.id] = true;
    setSelected(next);
  };

  const chosenIds = Object.entries(selected)
    .filter(([, v]) => v)
    .map(([id]) => id);
  const confirmTotal = chosenIds.reduce((sum, id) => {
    const preview = previewBillForRoom(id);
    return sum + (preview?.rent ?? 0) + (preview?.water ?? 0) + (preview?.electric ?? 0) + (preview?.common ?? 0);
  }, 0);

  const send = async () => {
    setIssuing(true);
    setError("");
    try {
      const res = await issueBills(chosenIds);
      setResult(res);
      setConfirmOpen(false);
      setSelected({});
    } catch (err) {
      setError(err instanceof Error ? err.message : "ออกบิลไม่สำเร็จ");
    } finally {
      setIssuing(false);
    }
  };

  const periodBills = bills
    .filter((b) => b.period === meterPeriod)
    .sort((a, b) => a.roomId.localeCompare(b.roomId));

  if (loadStatus === "loading") {
    return (
      <p className="text-base text-muted" role="status">
        กำลังโหลดข้อมูล…
      </p>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <header>
        <h1 className="text-2xl font-semibold">ออกบิล</h1>
        <p className="text-base text-muted">งวด {formatPeriodLabel(meterPeriod)}</p>
      </header>

      <div className="flex flex-wrap gap-2">
        {(["all", ...buildings.map((b) => b.code)] as const).map((b) => (
          <button
            key={b}
            type="button"
            onClick={() => setBuilding(b)}
            className={`min-h-11 rounded-2xl px-4 text-base ${
              building === b ? "bg-owner-primary font-semibold text-white" : "border border-line bg-surface"
            }`}
          >
            {b === "all" ? "ทุกตึก" : buildings.find((x) => x.code === b)?.label ?? b}
          </button>
        ))}
      </div>

      <div className="overflow-x-auto rounded-2xl border border-line bg-surface">
        <table className="w-full min-w-[52rem] text-base">
          <thead>
            <tr className="border-b border-line text-left text-muted">
              <th className="px-3 py-3">
                <input
                  type="checkbox"
                  checked={allSelected && selectable.length > 0}
                  onChange={toggleAll}
                  aria-label="เลือกทั้งหมดที่พร้อมออกบิล"
                  className="h-5 w-5"
                />
              </th>
              <th className="px-3 py-3">ห้อง</th>
              <th className="px-3 py-3 text-right">ค่าเช่า</th>
              <th className="px-3 py-3 text-right">น้ำ</th>
              <th className="px-3 py-3 text-right">ไฟ</th>
              <th className="px-3 py-3 text-right">ส่วนกลาง</th>
              <th className="px-3 py-3 text-right">รวม</th>
            </tr>
          </thead>
          <tbody>
            {rows.map(({ room, preview, recorded, issued }) => {
              const total = preview
                ? preview.rent + preview.water + preview.electric + preview.common
                : 0;
              return (
                <tr key={room.id} className="border-b border-line/70">
                  <td className="px-3 py-3">
                    <input
                      type="checkbox"
                      disabled={!recorded || !preview || issued}
                      checked={Boolean(selected[room.id])}
                      onChange={(e) => setSelected((s) => ({ ...s, [room.id]: e.target.checked }))}
                      className="h-5 w-5"
                      aria-label={`เลือกห้อง ${room.number}`}
                    />
                  </td>
                  <td className="px-3 py-3">
                    <span className="font-medium">{room.code}</span>
                    {issued ? (
                      <span className="ml-2 rounded-full bg-ok-bg px-2 py-0.5 text-sm text-accent-strong">
                        ออกแล้ว
                      </span>
                    ) : !recorded ? (
                      <span className="ml-2 rounded-full bg-warning-bg px-2 py-0.5 text-sm text-warning">
                        ยังไม่จดมิเตอร์
                      </span>
                    ) : null}
                  </td>
                  <td className="px-3 py-3 text-right tabular-nums">{preview ? formatBaht(preview.rent) : "—"}</td>
                  <td className="px-3 py-3 text-right tabular-nums">{preview ? formatBaht(preview.water) : "—"}</td>
                  <td className="px-3 py-3 text-right tabular-nums">{preview ? formatBaht(preview.electric) : "—"}</td>
                  <td className="px-3 py-3 text-right tabular-nums">{preview ? formatBaht(preview.common) : "—"}</td>
                  <td className="px-3 py-3 text-right font-semibold tabular-nums">
                    {preview ? formatBaht(total) : "—"}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {canIssueBills ? <button
        type="button"
        disabled={chosenIds.length === 0}
        onClick={() => setConfirmOpen(true)}
        className="min-h-11 rounded-2xl bg-owner-primary text-base font-semibold text-white disabled:opacity-50"
      >
        ออกบิลที่เลือก
      </button> : null}

      {error ? (
        <p className="text-sm text-danger" role="alert">
          {error}
        </p>
      ) : null}

      {result ? (
        <section className="rounded-2xl border border-line bg-surface p-4 text-base">
          <p>
            ออกบิลใหม่ {result.created} ห้อง · รวม {formatBaht(result.total)}
          </p>
          {result.skipped.length > 0 ? (
            <ul className="mt-2 flex flex-col gap-1 text-sm text-muted">
              {result.skipped.map((s) => (
                <li key={s.roomId}>
                  {s.roomCode}: {skipReasonLabels[s.reason] ?? s.reason}
                </li>
              ))}
            </ul>
          ) : null}
        </section>
      ) : null}

      {periodBills.length > 0 ? (
        <section className="rounded-2xl border border-line bg-surface p-4">
          <h2 className="mb-2 text-lg font-semibold">บิลงวดนี้</h2>
          <div className="overflow-x-auto">
            <table className="w-full min-w-[36rem] text-left text-base">
              <thead>
                <tr className="border-b border-line text-muted">
                  <th className="px-2 py-2">ห้อง</th>
                  <th className="px-2 py-2">ครบกำหนด</th>
                  <th className="px-2 py-2 text-right">ยอด</th>
                  <th className="px-2 py-2">สถานะ</th>
                </tr>
              </thead>
              <tbody>
                {periodBills.map((bill) => {
                  const room = filteredRooms.find((r) => r.id === bill.roomId);
                  return (
                    <tr key={bill.id} className="border-b border-line/70">
                      <td className="px-2 py-3">{room?.code ?? bill.roomId}</td>
                      <td className="px-2 py-3">{formatThaiDate(bill.dueDate)}</td>
                      <td className="px-2 py-3 text-right tabular-nums">
                        {formatBaht(bill.rent + bill.water + bill.electric + bill.common)}
                      </td>
                      <td className="px-2 py-3">{billStatusLabel(bill.status)}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}

      <OwnerModal
        open={confirmOpen}
        title="ยืนยันออกบิล"
        onClose={() => setConfirmOpen(false)}
        footer={
          <div className="flex gap-2">
            <button
              type="button"
              className="min-h-11 flex-1 rounded-2xl border border-line"
              onClick={() => setConfirmOpen(false)}
            >
              ยกเลิก
            </button>
            <button
              type="button"
              disabled={issuing}
              className="min-h-11 flex-1 rounded-2xl bg-owner-primary font-semibold text-white disabled:opacity-60"
              onClick={() => {
                void send();
              }}
            >
              {issuing ? "กำลังออกบิล…" : "ยืนยันออกบิล"}
            </button>
          </div>
        }
      >
        <p className="text-base">
          จะออกบิล {chosenIds.length} ห้อง ยอดรวม {formatBaht(confirmTotal)}
        </p>
      </OwnerModal>
    </div>
  );
}
