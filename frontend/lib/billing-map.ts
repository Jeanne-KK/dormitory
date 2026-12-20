import type { ApiBill, ApiMeterRoomEntry, ApiSlip } from "./billing-api.ts";
import { satangToBaht } from "./owner-api.ts";
import type { BillItem } from "./mock-data.ts";
import type { MeterDraft, MeterSnapshot, OwnerBill, PaymentSlip } from "./owner-data.ts";

const THAI_MONTHS = [
  "มกราคม",
  "กุมภาพันธ์",
  "มีนาคม",
  "เมษายน",
  "พฤษภาคม",
  "มิถุนายน",
  "กรกฎาคม",
  "สิงหาคม",
  "กันยายน",
  "ตุลาคม",
  "พฤศจิกายน",
  "ธันวาคม",
];

/** "2026-12" → "ธันวาคม 2569" (Buddhist era). Falls back to the raw string. */
export function formatPeriodLabel(period: string): string {
  const match = /^(\d{4})-(\d{2})$/.exec(period);
  if (!match) return period;
  const year = Number(match[1]);
  const month = Number(match[2]);
  if (month < 1 || month > 12) return period;
  return `${THAI_MONTHS[month - 1]} ${year + 543}`;
}

/** "YYYY-MM" for a date (default now), in the browser's local timezone. */
export function currentPeriod(now: Date = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  return `${year}-${month}`;
}

/** Maps an API bill onto the owner UI bill shape (baht money fields). */
export function billFromApi(api: ApiBill): OwnerBill {
  const status: OwnerBill["status"] =
    api.status === "issued" && api.overdue ? "overdue" : api.status;
  return {
    id: String(api.id),
    roomId: String(api.room_id),
    period: api.period,
    periodLabel: formatPeriodLabel(api.period),
    dueDate: api.due_date,
    status,
    rent: satangToBaht(api.rent),
    water: satangToBaht(api.water_fee),
    electric: satangToBaht(api.electric_fee),
    common: satangToBaht(api.common_fee),
    waterUnits: api.water_units,
    electricUnits: api.electric_units,
  };
}

/** Maps an API slip onto the owner UI slip shape. */
export function slipFromApi(api: ApiSlip): PaymentSlip {
  return {
    id: String(api.id),
    billId: String(api.bill_id),
    roomId: String(api.room_id),
    roomCode: api.room_code,
    tenantName: api.tenant_name,
    amount: satangToBaht(api.amount),
    billAmount: satangToBaht(api.amount),
    transferredAt: api.transferred_at ?? api.created_at,
    status: api.status,
    rejectReason: api.reject_reason ?? undefined,
  };
}

export type MeterState = {
  metersPrev: MeterSnapshot[];
  meterDrafts: Record<string, MeterDraft>;
  meterRecorded: Record<string, boolean>;
};

/** Maps meter room entries onto the provider's per-room meter state. */
export function meterStateFromApi(rooms: ApiMeterRoomEntry[]): MeterState {
  const metersPrev: MeterSnapshot[] = [];
  const meterDrafts: Record<string, MeterDraft> = {};
  const meterRecorded: Record<string, boolean> = {};
  for (const room of rooms) {
    const roomId = String(room.room_id);
    metersPrev.push({ roomId, water: room.water_prev, electric: room.electric_prev });
    meterDrafts[roomId] = {
      roomId,
      water: room.water_current === null ? "" : String(room.water_current),
      electric: room.electric_current === null ? "" : String(room.electric_current),
    };
    meterRecorded[roomId] = room.recorded;
  }
  return { metersPrev, meterDrafts, meterRecorded };
}

export type TenantBillStatus = "unpaid" | "pending_review" | "paid" | "overdue";

/** Tenant-facing effective status derived from the bill state. */
export function tenantEffectiveStatus(bill: ApiBill): TenantBillStatus {
  if (bill.status === "paid") return "paid";
  if (bill.status === "pending_slip") return "pending_review";
  if (bill.overdue) return "overdue";
  return "unpaid";
}

/** Bill line items in baht for the tenant bill detail page. */
export function billItems(bill: ApiBill): BillItem[] {
  const items: BillItem[] = [
    { label: "ค่าเช่า", detail: `ห้อง ${bill.room_number}`, amount: satangToBaht(bill.rent) },
  ];
  if (bill.water_units > 0) {
    items.push({ label: "ค่าน้ำ", detail: `${bill.water_units} หน่วย`, amount: satangToBaht(bill.water_fee) });
  }
  if (bill.electric_units > 0) {
    items.push({ label: "ค่าไฟ", detail: `${bill.electric_units} หน่วย`, amount: satangToBaht(bill.electric_fee) });
  }
  if (bill.common_fee > 0) {
    items.push({ label: "ค่าส่วนกลาง", amount: satangToBaht(bill.common_fee) });
  }
  if (bill.late_fee > 0) {
    items.push({ label: "ค่าปรับล่าช้า", amount: satangToBaht(bill.late_fee) });
  }
  return items;
}
