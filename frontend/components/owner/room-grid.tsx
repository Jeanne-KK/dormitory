"use client";

import { useMemo, useState, type FormEvent } from "react";
import Link from "next/link";
import { OwnerDrawer } from "@/components/owner/owner-drawer";
import { OwnerModal } from "@/components/owner/owner-modal";
import { RoomStatusBadge } from "@/components/owner/room-status-badge";
import { useOwner } from "@/components/owner/owner-provider";
import type { Room, RoomStatus } from "@/lib/owner-data";
import { getTenantForRoom } from "@/lib/owner-data";
import { formatBaht } from "@/lib/format";
import { useAuth } from "@/components/auth-provider";
import { Permission, hasPermission } from "@/lib/permissions.ts";

const statuses: { value: RoomStatus | "all"; label: string }[] = [
  { value: "all", label: "ทุกสถานะ" },
  { value: "occupied", label: "มีผู้เช่า" },
  { value: "vacant", label: "ว่าง" },
  { value: "overdue", label: "ค้างชำระ" },
  { value: "maintenance", label: "ซ่อมบำรุง" },
  { value: "reserved", label: "จอง" },
];

const creatableStatuses = [
  { value: "vacant", label: "ว่าง" },
  { value: "reserved", label: "จอง" },
  { value: "maintenance", label: "ซ่อมบำรุง" },
];

function roomOutstanding(roomId: string, bills: ReturnType<typeof useOwner>["bills"]) {
  return bills
    .filter((b) => b.roomId === roomId && (b.status === "overdue" || b.status === "issued" || b.status === "pending_slip"))
    .reduce((sum, b) => sum + b.rent + b.water + b.electric + b.common, 0);
}

export function RoomGrid() {
  const { user } = useAuth();
  const canManageProperties = hasPermission(user, Permission.PropertiesManage);
  const {
    filteredRooms,
    tenants,
    bills,
    buildings,
    loadStatus,
    loadError,
    reload,
    createRoom,
  } = useOwner();
  const [statusFilter, setStatusFilter] = useState<RoomStatus | "all">("all");
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState<Room | null>(null);
  const [createOpen, setCreateOpen] = useState(false);

  const rooms = useMemo(() => {
    return filteredRooms.filter((room) => {
      if (statusFilter !== "all" && room.status !== statusFilter) return false;
      if (!query.trim()) return true;
      const tenant = getTenantForRoom(room.id, tenants);
      const hay = `${room.number} ${room.code} ${tenant?.name ?? ""}`.toLowerCase();
      return hay.includes(query.trim().toLowerCase());
    });
  }, [filteredRooms, query, statusFilter, tenants]);

  const floors = useMemo(() => {
    const map = new Map<string, Room[]>();
    for (const room of rooms) {
      const key = `${room.building}-${room.floor}`;
      const list = map.get(key) ?? [];
      list.push(room);
      map.set(key, list);
    }
    return [...map.entries()].sort(([a], [b]) => a.localeCompare(b));
  }, [rooms]);

  const selectedTenant = selected ? getTenantForRoom(selected.id, tenants) : undefined;
  const outstanding = selected ? roomOutstanding(selected.id, bills) : 0;

  const buildingLabel = (code: string) =>
    buildings.find((b) => b.code === code)?.label ?? `อาคาร ${code}`;

  if (loadStatus === "loading") {
    return (
      <p className="rounded-2xl border border-line bg-surface px-4 py-8 text-center text-muted" role="status">
        กำลังโหลดห้อง…
      </p>
    );
  }

  if (loadStatus === "error") {
    return (
      <div className="rounded-2xl border border-line bg-surface px-4 py-8 text-center">
        <p className="text-muted">{loadError}</p>
        <button
          type="button"
          onClick={() => {
            void reload();
          }}
          className="mt-3 min-h-11 rounded-2xl bg-owner-primary px-5 font-semibold text-white"
        >
          ลองใหม่
        </button>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <label className="flex flex-1 flex-col gap-1.5">
          <span className="text-base font-medium">ค้นหาเลขห้องหรือชื่อ</span>
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="min-h-11 rounded-2xl border border-line bg-surface px-3 text-base"
            placeholder="เช่น 305 หรือ มินตรา"
          />
        </label>
        <label className="flex flex-col gap-1.5 sm:w-48">
          <span className="text-base font-medium">สถานะ</span>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value as RoomStatus | "all")}
            className="min-h-11 rounded-2xl border border-line bg-surface px-3 text-base"
          >
            {statuses.map((s) => (
              <option key={s.value} value={s.value}>
                {s.label}
              </option>
            ))}
          </select>
        </label>
        {canManageProperties ? (
          <button
            type="button"
            className="min-h-11 rounded-2xl bg-owner-primary px-5 text-base font-semibold text-white"
            onClick={() => setCreateOpen(true)}
            disabled={buildings.length === 0}
          >
            เพิ่มห้อง
          </button>
        ) : null}
      </div>

      {floors.length === 0 ? (
        <p className="rounded-2xl border border-line bg-surface px-4 py-8 text-center text-muted">
          ไม่พบห้องตามที่ค้นหา
        </p>
      ) : (
        floors.map(([key, floorRooms]) => {
          const [building, floor] = key.split("-");
          return (
            <section key={key} className="rounded-2xl border border-line bg-surface p-4">
              <h2 className="mb-3 text-base font-semibold">
                {buildingLabel(building!)} · ชั้น {floor}
              </h2>
              <div className="-mx-1 overflow-x-auto px-1 pb-1">
                <div className="flex min-w-max gap-2">
                  {floorRooms.map((room) => {
                    const tenant = getTenantForRoom(room.id, tenants);
                    return (
                      <button
                        key={room.id}
                        type="button"
                        onClick={() => setSelected(room)}
                        className="flex w-36 shrink-0 flex-col gap-2 rounded-2xl border border-line bg-background p-3 text-left"
                      >
                        <p className="text-lg font-semibold">ห้อง {room.number}</p>
                        <RoomStatusBadge status={room.status} />
                        <p className="wrap-anywhere text-sm text-muted">
                          {tenant?.shortName ?? "— ไม่มีผู้เช่า —"}
                        </p>
                      </button>
                    );
                  })}
                </div>
              </div>
            </section>
          );
        })
      )}

      <OwnerDrawer
        open={Boolean(selected)}
        title={selected ? `ห้อง ${selected.number}` : ""}
        onClose={() => setSelected(null)}
      >
        {selected ? (
          <div className="flex flex-col gap-4">
            <RoomStatusBadge status={selected.status} />
            <dl className="grid gap-2 text-base">
              <div className="flex justify-between gap-3">
                <dt className="text-muted">ผู้เช่า</dt>
                <dd className="wrap-anywhere text-right font-medium">{selectedTenant?.name ?? "—"}</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted">ยอดค้าง</dt>
                <dd className="font-semibold tabular-nums">{formatBaht(outstanding)}</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-muted">ค่าเช่า</dt>
                <dd className="tabular-nums">{formatBaht(selected.rent)}</dd>
              </div>
            </dl>
            <Link
              href={`/owner/rooms/${selected.id}`}
              className="flex min-h-11 items-center justify-center rounded-2xl bg-owner-primary text-base font-semibold text-white"
            >
              ดูรายละเอียดห้อง
            </Link>
          </div>
        ) : null}
      </OwnerDrawer>

      {canManageProperties ? <CreateRoomModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        buildings={buildings}
        onCreate={async (input) => {
          await createRoom(input);
          setCreateOpen(false);
        }}
      /> : null}
    </div>
  );
}

function CreateRoomModal({
  open,
  onClose,
  buildings,
  onCreate,
}: {
  open: boolean;
  onClose: () => void;
  buildings: { id: number; code: string; label: string }[];
  onCreate: (input: {
    buildingId: number;
    number: string;
    floor: number;
    rent: number;
    status: string;
  }) => Promise<void>;
}) {
  const [buildingId, setBuildingId] = useState<number>(buildings[0]?.id ?? 0);
  const [number, setNumber] = useState("");
  const [floor, setFloor] = useState("1");
  const [rent, setRent] = useState("");
  const [status, setStatus] = useState("vacant");
  const [error, setError] = useState("");

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedNumber = number.trim();
    const floorNum = Number(floor);
    const rentNum = Number(rent);
    if (!buildingId) {
      setError("เลือกตึกก่อน");
      return;
    }
    if (!trimmedNumber) {
      setError("กรอกเลขห้อง");
      return;
    }
    if (!Number.isInteger(floorNum) || floorNum < 1 || floorNum > 100) {
      setError("ชั้นต้องเป็นเลข 1-100");
      return;
    }
    if (!Number.isFinite(rentNum) || rentNum < 0) {
      setError("ค่าเช่าไม่ถูกต้อง");
      return;
    }
    setError("");
    onCreate({
      buildingId,
      number: trimmedNumber,
      floor: floorNum,
      rent: rentNum,
      status,
    }).catch((err) => {
      setError(err instanceof Error ? err.message : "สร้างห้องไม่สำเร็จ");
    });
  }

  return (
    <OwnerModal open={open} title="เพิ่มห้องใหม่" onClose={onClose}>
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <label className="flex flex-col gap-1.5 text-base">
          ตึก
          <select
            value={buildingId}
            onChange={(e) => setBuildingId(Number(e.target.value))}
            className="min-h-11 rounded-2xl border border-line bg-background px-3"
          >
            {buildings.map((b) => (
              <option key={b.id} value={b.id}>
                {b.label}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col gap-1.5 text-base">
          เลขห้อง
          <input
            value={number}
            onChange={(e) => setNumber(e.target.value)}
            className="min-h-11 rounded-2xl border border-line bg-background px-3"
            placeholder="เช่น 305"
            required
          />
        </label>
        <div className="grid grid-cols-2 gap-3">
          <label className="flex flex-col gap-1.5 text-base">
            ชั้น
            <input
              type="number"
              min={1}
              max={100}
              value={floor}
              onChange={(e) => setFloor(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3 tabular-nums"
              required
            />
          </label>
          <label className="flex flex-col gap-1.5 text-base">
            ค่าเช่า (บาท/เดือน)
            <input
              type="number"
              min={0}
              value={rent}
              onChange={(e) => setRent(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3 tabular-nums"
              required
            />
          </label>
        </div>
        <label className="flex flex-col gap-1.5 text-base">
          สถานะเริ่มต้น
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            className="min-h-11 rounded-2xl border border-line bg-background px-3"
          >
            {creatableStatuses.map((s) => (
              <option key={s.value} value={s.value}>
                {s.label}
              </option>
            ))}
          </select>
        </label>
        {error ? (
          <p className="text-sm text-danger" role="alert">
            {error}
          </p>
        ) : null}
        <button
          type="submit"
          className="min-h-11 rounded-2xl bg-owner-primary text-base font-semibold text-white"
        >
          สร้างห้อง
        </button>
      </form>
    </OwnerModal>
  );
}
