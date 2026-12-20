"use client";

import Link from "next/link";
import { useMemo, useRef, useState } from "react";
import { MeterRow } from "@/components/owner/meter-row";
import { useOwner } from "@/components/owner/owner-provider";
import { formatPeriodLabel } from "@/lib/billing-map";
import { useAuth } from "@/components/auth-provider";
import { Permission, hasPermission } from "@/lib/permissions.ts";

export default function OwnerMetersPage() {
  const { user } = useAuth();
  const canEditMeters = hasPermission(user, Permission.MetersManage);
  const canViewBilling = hasPermission(user, Permission.BillsRead);
  const {
    filteredRooms,
    metersPrev,
    meterDrafts,
    meterRecorded,
    rates,
    updateMeterDraft,
    saveMeters,
    buildings,
    loadStatus,
    meterPeriod,
  } = useOwner();
  const [building, setBuilding] = useState<string>("");
  const [floor, setFloor] = useState<number | null>(null);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  const activeBuilding = building || buildings[0]?.code || "";
  const floors = useMemo(() => {
    const set = new Set(
      filteredRooms
        .filter((r) => (activeBuilding ? r.building === activeBuilding : true))
        .map((r) => r.floor),
    );
    return [...set].sort((a, b) => a - b);
  }, [activeBuilding, filteredRooms]);
  const activeFloor = floor ?? floors[0] ?? null;

  const rooms = useMemo(
    () =>
      filteredRooms
        .filter(
          (r) =>
            r.building === activeBuilding &&
            r.floor === activeFloor &&
            r.tenantId,
        )
        .sort((a, b) => a.number.localeCompare(b.number)),
    [activeBuilding, activeFloor, filteredRooms],
  );

  const inputRefs = useRef<Record<string, { water: HTMLInputElement | null; electric: HTMLInputElement | null }>>(
    {},
  );

  const recordedCount = rooms.filter((r) => meterRecorded[r.id]).length;

  const focusNext = (roomId: string, field: "water" | "electric") => {
    const index = rooms.findIndex((r) => r.id === roomId);
    if (field === "water") {
      inputRefs.current[roomId]?.electric?.focus();
      return;
    }
    const next = rooms[index + 1];
    if (next) inputRefs.current[next.id]?.water?.focus();
  };

  const bindRef = (roomId: string, field: "water" | "electric") => (element: HTMLInputElement | null) => {
    const bucket = inputRefs.current[roomId] ?? { water: null, electric: null };
    bucket[field] = element;
    inputRefs.current[roomId] = bucket;
  };

  const onSave = async () => {
    setSaving(true);
    setError("");
    setMessage("");
    try {
      const roomIds = rooms.filter((r) => meterRecorded[r.id]).map((r) => r.id);
      const count = await saveMeters(roomIds);
      setMessage(`บันทึกมิเตอร์ ${count} ห้องแล้ว`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "บันทึกไม่สำเร็จ");
    } finally {
      setSaving(false);
    }
  };

  if (loadStatus === "loading") {
    return (
      <p className="text-base text-muted" role="status">
        กำลังโหลดข้อมูลห้อง…
      </p>
    );
  }

  return (
    <div className="flex flex-col gap-4 pb-28 md:pb-20">
      <header>
        <h1 className="text-2xl font-semibold">จดมิเตอร์</h1>
        <p className="text-base text-muted">
          งวด {formatPeriodLabel(meterPeriod)} · กรอกค่าน้ำและไฟ กด Enter เพื่อไปช่องถัดไป
        </p>
      </header>

      <div className="flex flex-wrap gap-2">
        {buildings.map((b) => (
          <button
            key={b.code}
            type="button"
            onClick={() => {
              setBuilding(b.code);
              setFloor(null);
            }}
            className={`min-h-11 rounded-2xl px-4 text-base ${
              activeBuilding === b.code ? "bg-owner-primary font-semibold text-white" : "border border-line bg-surface"
            }`}
          >
            {b.label}
          </button>
        ))}
        {floors.map((f) => (
          <button
            key={f}
            type="button"
            onClick={() => setFloor(f)}
            className={`min-h-11 rounded-2xl px-4 text-base ${
              activeFloor === f ? "bg-owner-primary font-semibold text-white" : "border border-line bg-surface"
            }`}
          >
            ชั้น {f}
          </button>
        ))}
      </div>

      {rooms.length === 0 ? (
        <p className="text-muted">ไม่มีห้องที่ต้องจดในชั้นนี้</p>
      ) : (
        <div className="overflow-x-auto rounded-2xl border border-line bg-surface">
          <table className="w-full min-w-[44rem] text-left text-base">
            <thead>
              <tr className="border-b border-line text-muted">
                <th className="px-3 py-3">ห้อง</th>
                <th className="px-3 py-3">น้ำเดือนก่อน</th>
                <th className="px-3 py-3">ไฟเดือนก่อน</th>
                <th className="px-3 py-3">น้ำใหม่</th>
                <th className="px-3 py-3">ไฟใหม่</th>
                <th className="px-3 py-3">หน่วยที่ใช้</th>
              </tr>
            </thead>
            <tbody>
              {rooms.map((room) => {
                const prev = metersPrev.find((m) => m.roomId === room.id);
                const draft = meterDrafts[room.id] ?? { roomId: room.id, water: "", electric: "" };
                if (!prev) return null;
                return (
                  <MeterRow
                    key={room.id}
                    roomId={room.id}
                    roomNumber={room.number}
                    waterPrev={prev.water}
                    electricPrev={prev.electric}
                    water={draft.water}
                    electric={draft.electric}
                    rates={rates}
                    onChange={(field, value) => updateMeterDraft(room.id, field, value)}
                    waterInputRef={bindRef(room.id, "water")}
                    electricInputRef={bindRef(room.id, "electric")}
                    onEnterWater={() => focusNext(room.id, "water")}
                    onEnterElectric={() => focusNext(room.id, "electric")}
                  />
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      {message ? (
        <p className="text-sm text-room-occupied" role="status">
          {message}
        </p>
      ) : null}
      {error ? (
        <p className="text-sm text-danger" role="alert">
          {error}
        </p>
      ) : null}

      <div className="fixed inset-x-0 bottom-14 z-20 border-t border-line bg-surface px-4 py-3 md:bottom-0">
        <div className="mx-auto flex max-w-7xl flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <p className="text-base">
            กรอกแล้ว <span className="font-semibold tabular-nums">{recordedCount}</span>/
            <span className="tabular-nums">{rooms.length}</span> ห้อง
          </p>
          <div className="flex gap-2">
            {canEditMeters ? <button
              type="button"
              disabled={saving || recordedCount === 0}
              onClick={() => {
                void onSave();
              }}
              className="flex min-h-11 items-center justify-center rounded-2xl border border-line bg-background px-5 text-base font-semibold disabled:opacity-50"
            >
              {saving ? "กำลังบันทึก…" : "บันทึกมิเตอร์"}
            </button> : null}
            {canViewBilling ? <Link
              href="/owner/billing"
              className="flex min-h-11 items-center justify-center rounded-2xl bg-owner-primary px-5 text-base font-semibold text-white"
            >
              ไปออกบิล
            </Link> : null}
          </div>
        </div>
      </div>
    </div>
  );
}
