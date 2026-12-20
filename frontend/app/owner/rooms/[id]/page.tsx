"use client";

import { Suspense, use, useState, type FormEvent } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { OwnerModal } from "@/components/owner/owner-modal";
import { RoomStatusBadge } from "@/components/owner/room-status-badge";
import { useOwner, type CreateContractInput } from "@/components/owner/owner-provider";
import { getRoom, getTenantForRoom, maskNationalId } from "@/lib/owner-data";
import { formatBaht, formatThaiDate, toInputDate } from "@/lib/format";
import { useAuth } from "@/components/auth-provider";
import { Permission, hasPermission } from "@/lib/permissions.ts";

const checklist = [
  "ผนังและเพดานไม่มีรอยแตก",
  "ประตูและหน้าต่างปิดสนิท",
  "กุญแจครบ",
  "มิเตอร์น้ำไฟอ่านค่าได้",
  "ห้องน้ำไม่รั่ว",
];

export default function RoomDetailPage({ params }: { params: Promise<{ id: string }> }) {
  return (
    <Suspense fallback={<p className="text-sm text-muted">กำลังโหลดห้อง...</p>}>
      <RoomDetail params={params} />
    </Suspense>
  );
}

function RoomDetail({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const { user } = useAuth();
  const canManageProperties = hasPermission(user, Permission.PropertiesManage);
  const canManageContracts = hasPermission(user, Permission.ContractsManage);
  const {
    rooms,
    tenants,
    bills,
    buildings,
    endContract,
    updateRoom,
    createContract,
    loadStatus,
    loadError,
    reload,
  } = useOwner();
  const [checkOpen, setCheckOpen] = useState(false);
  const [checks, setChecks] = useState<Record<string, boolean>>({});
  const [actionError, setActionError] = useState("");
  const [editOpen, setEditOpen] = useState(false);
  const [contractOpen, setContractOpen] = useState(false);

  if (loadStatus === "loading") {
    return (
      <p className="text-sm text-muted" role="status">
        กำลังโหลดห้อง…
      </p>
    );
  }

  if (loadStatus === "error") {
    return (
      <div className="rounded-2xl border border-line bg-surface p-4">
        <p className="text-base text-muted">{loadError}</p>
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

  const room = getRoom(id, rooms);
  if (!room) notFound();

  const tenant = getTenantForRoom(room.id, tenants);
  const roomBills = bills.filter((b) => b.roomId === room.id).slice(0, 6);
  const buildingLabel =
    buildings.find((b) => b.code === room.building)?.label ?? `อาคาร ${room.building}`;

  const completeChecklist = async () => {
    setActionError("");
    try {
      if (tenant) {
        await endContract(tenant.id, {});
      }
      setCheckOpen(false);
      setChecks({});
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "บันทึกไม่สำเร็จ");
    }
  };

  return (
    <div className="flex flex-col gap-5">
      <Link href="/owner/rooms" className="inline-flex min-h-11 items-center gap-1 text-base font-medium text-room-occupied">
        ← กลับผังห้อง
      </Link>
      <header>
        <h1 className="text-2xl font-semibold">ห้อง {room.number}</h1>
        <p className="text-base text-muted">
          {buildingLabel} · ชั้น {room.floor} · รหัส {room.code}
        </p>
        <div className="mt-2">
          <RoomStatusBadge status={room.status} />
        </div>
      </header>

      <section className="rounded-2xl border border-line bg-surface p-4">
        <h2 className="mb-3 text-lg font-semibold">ผู้เช่าปัจจุบัน</h2>
        {tenant ? (
          <dl className="grid gap-2 text-base">
            <Row label="ชื่อ" value={tenant.name} />
            <Row label="เบอร์โทร" value={tenant.phone} />
            <Row label="บัตรประชาชน" value={tenant.nationalId ? maskNationalId(tenant.nationalId) : "—"} />
          </dl>
        ) : (
          <p className="text-muted">ยังไม่มีผู้เช่าในห้องนี้</p>
        )}
      </section>

      <section className="rounded-2xl border border-line bg-surface p-4">
        <h2 className="mb-3 text-lg font-semibold">สัญญาและมัดจำ</h2>
        {tenant ? (
          <dl className="grid gap-2 text-base">
            <Row label="เริ่มสัญญา" value={formatThaiDate(tenant.contractStart)} />
            <Row label="หมดสัญญา" value={formatThaiDate(tenant.contractEnd)} />
            <Row label="มัดจำ" value={formatBaht(tenant.deposit)} />
            <Row label="ค่าเช่า" value={formatBaht(room.rent)} />
          </dl>
        ) : (
          <p className="text-muted">ยังไม่มีข้อมูลสัญญา</p>
        )}
      </section>

      <section className="rounded-2xl border border-line bg-surface p-4">
        <h2 className="mb-3 text-lg font-semibold">ประวัติบิล</h2>
        {roomBills.length === 0 ? (
          <p className="text-muted">ยังไม่มีบิลสำหรับห้องนี้</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[28rem] text-left text-base">
              <thead>
                <tr className="border-b border-line text-muted">
                  <th className="px-2 py-2">งวด</th>
                  <th className="px-2 py-2 text-right">ยอด</th>
                  <th className="px-2 py-2">สถานะ</th>
                </tr>
              </thead>
              <tbody>
                {roomBills.map((bill) => (
                  <tr key={bill.id} className="border-b border-line/70">
                    <td className="px-2 py-3">{bill.periodLabel}</td>
                    <td className="px-2 py-3 text-right tabular-nums">
                      {formatBaht(bill.rent + bill.water + bill.electric + bill.common)}
                    </td>
                    <td className="px-2 py-3">{billStatusLabel(bill.status)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {actionError ? (
        <p className="rounded-2xl border border-line bg-surface px-4 py-3 text-sm text-danger" role="alert">
          {actionError}
        </p>
      ) : null}

      <div className="flex flex-col gap-2 sm:flex-row">
        {canManageContracts ? <button
          type="button"
          className="min-h-11 flex-1 rounded-2xl bg-owner-primary text-base font-semibold text-white"
          onClick={() => setContractOpen(true)}
          disabled={Boolean(tenant)}
        >
          {tenant ? "มีผู้เช่าอยู่แล้ว" : "เพิ่มผู้เช่า (สร้างสัญญา)"}
        </button> : null}
        {canManageContracts ? <button
          type="button"
          className="min-h-11 flex-1 rounded-2xl border border-line bg-surface text-base font-semibold"
          onClick={() => setCheckOpen(true)}
          disabled={!tenant}
        >
          ย้ายออก (จบสัญญา)
        </button> : null}
        {canManageProperties ? <button
          type="button"
          className="min-h-11 flex-1 rounded-2xl border border-line bg-surface text-base font-semibold"
          onClick={() => setEditOpen(true)}
        >
          แก้ไขข้อมูลห้อง
        </button> : null}
      </div>

      <OwnerModal
        open={checkOpen}
        title="เช็คลิสต์ย้ายออก"
        onClose={() => setCheckOpen(false)}
        footer={
          <button
            type="button"
            onClick={() => {
              void completeChecklist();
            }}
            className="flex min-h-11 w-full items-center justify-center rounded-2xl bg-owner-primary text-base font-semibold text-white"
          >
            จบสัญญาและปล่อยห้อง
          </button>
        }
      >
        <p className="mb-3 text-sm text-muted">
          ตรวจรายการแล้วกดจบสัญญา ห้องจะกลับเป็นว่าง และถอด role tenant ของผู้เช่า (ถ้ามี) โดยสิทธิ์อื่นยังคงอยู่
        </p>
        <ul className="flex flex-col gap-3">
          {checklist.map((item) => (
            <li key={item}>
              <label className="flex min-h-11 items-center gap-3 text-base">
                <input
                  type="checkbox"
                  checked={checks[item] ?? false}
                  onChange={(e) => setChecks((c) => ({ ...c, [item]: e.target.checked }))}
                  className="h-5 w-5"
                />
                {item}
              </label>
            </li>
          ))}
        </ul>
        {actionError ? (
          <p className="mt-3 text-sm text-danger" role="alert">
            {actionError}
          </p>
        ) : null}
      </OwnerModal>

      <CreateContractModal
        open={contractOpen}
        roomId={room.id}
        defaultDeposit={room.rent * 2}
        onClose={() => setContractOpen(false)}
        onCreate={async (input) => {
          await createContract(input);
          setContractOpen(false);
        }}
      />

      <EditRoomModal
        open={editOpen}
        room={room}
        onClose={() => setEditOpen(false)}
        onSave={async (input) => {
          await updateRoom(room.id, input);
          setEditOpen(false);
        }}
      />
    </div>
  );
}

function CreateContractModal({
  open,
  roomId,
  defaultDeposit,
  onClose,
  onCreate,
}: {
  open: boolean;
  roomId: string;
  defaultDeposit: number;
  onClose: () => void;
  onCreate: (input: CreateContractInput) => Promise<void>;
}) {
  const today = toInputDate(new Date());
  const nextYear = toInputDate(new Date(new Date().setFullYear(new Date().getFullYear() + 1)));
  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [nationalId, setNationalId] = useState("");
  const [emergencyName, setEmergencyName] = useState("");
  const [emergencyPhone, setEmergencyPhone] = useState("");
  const [startDate, setStartDate] = useState(today);
  const [endDate, setEndDate] = useState(nextYear);
  const [deposit, setDeposit] = useState(String(defaultDeposit));
  const [error, setError] = useState("");

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedName = name.trim();
    const trimmedPhone = phone.trim();
    const depositNum = Number(deposit);
    const trimmedNationalId = nationalId.replace(/\D/g, "");
    if (!trimmedName) {
      setError("กรอกชื่อผู้เช่า");
      return;
    }
    if (!trimmedPhone) {
      setError("กรอกเบอร์โทรผู้เช่า");
      return;
    }
    if (!startDate || !endDate || endDate < startDate) {
      setError("วันสิ้นสุดสัญญาต้องไม่ก่อนวันเริ่มสัญญา");
      return;
    }
    if (!Number.isFinite(depositNum) || depositNum < 0) {
      setError("มัดจำไม่ถูกต้อง");
      return;
    }
    if (nationalId.trim() && trimmedNationalId.length !== 13) {
      setError("เลขบัตรประชาชนต้องเป็น 13 หลัก");
      return;
    }
    setError("");
    onCreate({
      roomId,
      name: trimmedName,
      phone: trimmedPhone,
      email: email.trim() || undefined,
      nationalId: trimmedNationalId || undefined,
      emergencyName: emergencyName.trim() || undefined,
      emergencyPhone: emergencyPhone.trim() || undefined,
      deposit: depositNum,
      startDate,
      endDate,
    }).catch((err) => {
      setError(err instanceof Error ? err.message : "สร้างสัญญาไม่สำเร็จ");
    });
  }

  return (
    <OwnerModal open={open} title="เพิ่มผู้เช่า (สร้างสัญญา)" onClose={onClose}>
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <label className="flex flex-col gap-1.5 text-base">
          ชื่อผู้เช่า
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            className="min-h-11 rounded-2xl border border-line bg-background px-3"
            placeholder="ชื่อ-นามสกุล"
            required
          />
        </label>
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="flex flex-col gap-1.5 text-base">
            เบอร์โทร
            <input
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
              placeholder="08x-xxx-xxxx"
              required
            />
          </label>
          <label className="flex flex-col gap-1.5 text-base">
            อีเมล (ถ้ามีบัญชี)
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
              placeholder="ผูกกับบัญชีผู้เช่าในระบบ"
            />
          </label>
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="flex flex-col gap-1.5 text-base">
            วันเริ่มสัญญา
            <input
              type="date"
              value={startDate}
              onChange={(e) => setStartDate(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
              required
            />
          </label>
          <label className="flex flex-col gap-1.5 text-base">
            วันสิ้นสุดสัญญา
            <input
              type="date"
              value={endDate}
              onChange={(e) => setEndDate(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
              required
            />
          </label>
        </div>
        <label className="flex flex-col gap-1.5 text-base">
          มัดจำ (บาท)
          <input
            type="number"
            min={0}
            value={deposit}
            onChange={(e) => setDeposit(e.target.value)}
            className="min-h-11 rounded-2xl border border-line bg-background px-3 tabular-nums"
            required
          />
        </label>
        <label className="flex flex-col gap-1.5 text-base">
          เลขบัตรประชาชน (ไม่บังคับ)
          <input
            value={nationalId}
            onChange={(e) => setNationalId(e.target.value)}
            className="min-h-11 rounded-2xl border border-line bg-background px-3 tabular-nums"
            placeholder="13 หลัก"
            inputMode="numeric"
          />
        </label>
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="flex flex-col gap-1.5 text-base">
            ผู้ติดต่อฉุกเฉิน (ไม่บังคับ)
            <input
              value={emergencyName}
              onChange={(e) => setEmergencyName(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
            />
          </label>
          <label className="flex flex-col gap-1.5 text-base">
            เบอร์ผู้ติดต่อฉุกเฉิน
            <input
              value={emergencyPhone}
              onChange={(e) => setEmergencyPhone(e.target.value)}
              className="min-h-11 rounded-2xl border border-line bg-background px-3"
            />
          </label>
        </div>
        {error ? (
          <p className="text-sm text-danger" role="alert">
            {error}
          </p>
        ) : null}
        <button
          type="submit"
          className="min-h-11 rounded-2xl bg-owner-primary text-base font-semibold text-white"
        >
          สร้างสัญญา
        </button>
      </form>
    </OwnerModal>
  );
}

function EditRoomModal({
  open,
  room,
  onClose,
  onSave,
}: {
  open: boolean;
  room: { number: string; floor: number; rent: number };
  onClose: () => void;
  onSave: (input: { number: string; floor: number; rent: number }) => Promise<void>;
}) {
  const [number, setNumber] = useState(room.number);
  const [floor, setFloor] = useState(String(room.floor));
  const [rent, setRent] = useState(String(room.rent));
  const [error, setError] = useState("");

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedNumber = number.trim();
    const floorNum = Number(floor);
    const rentNum = Number(rent);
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
    onSave({ number: trimmedNumber, floor: floorNum, rent: rentNum }).catch((err) => {
      setError(err instanceof Error ? err.message : "บันทึกไม่สำเร็จ");
    });
  }

  return (
    <OwnerModal open={open} title="แก้ไขข้อมูลห้อง" onClose={onClose}>
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <label className="flex flex-col gap-1.5 text-base">
          เลขห้อง
          <input
            value={number}
            onChange={(e) => setNumber(e.target.value)}
            className="min-h-11 rounded-2xl border border-line bg-background px-3"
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
        {error ? (
          <p className="text-sm text-danger" role="alert">
            {error}
          </p>
        ) : null}
        <button
          type="submit"
          className="min-h-11 rounded-2xl bg-owner-primary text-base font-semibold text-white"
        >
          บันทึก
        </button>
      </form>
    </OwnerModal>
  );
}

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex justify-between gap-3">
      <dt className="text-muted">{label}</dt>
      <dd className="wrap-anywhere text-right font-medium">{value}</dd>
    </div>
  );
}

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
