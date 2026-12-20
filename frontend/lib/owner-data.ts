import type { UtilityRates } from "@/lib/owner-billing";

export const REFERENCE_TODAY = "2026-11-15";
export const CURRENT_PERIOD = "2569-11";
export const CURRENT_PERIOD_LABEL = "พฤศจิกายน 2569";
export const PREVIOUS_PERIOD = "2569-10";

export const ownerDorm = {
  name: "หอพักโดมิ",
  shortName: "โดมิ",
};

export const owner = {
  greetingName: "อาจารย์สมชาย",
  name: "สมชาย ใจดี",
};

// Building codes come from the database, so they are arbitrary strings.
// Mock seeds use "A" | "B".
export type BuildingCode = string;
export type BuildingFilter = "all" | BuildingCode;

export const buildings: { code: BuildingCode; label: string }[] = [
  { code: "A", label: "อาคาร A" },
  { code: "B", label: "อาคาร B" },
];

export type RoomStatus = "vacant" | "occupied" | "overdue" | "maintenance" | "reserved";

export type Room = {
  id: string;
  /** Display code such as "A-305" — matches the mock ids by design. */
  code: string;
  number: string;
  building: BuildingCode;
  floor: number;
  status: RoomStatus;
  rent: number;
  tenantId: string | null;
};

export type Tenant = {
  id: string;
  name: string;
  shortName: string;
  roomId: string;
  phone: string;
  lineLinked: boolean;
  contractStart: string;
  contractEnd: string;
  deposit: number;
  nationalId: string;
  emergencyName: string;
  emergencyPhone: string;
  documents: string[];
};

export type MeterSnapshot = {
  roomId: string;
  water: number;
  electric: number;
};

export type MeterDraft = {
  roomId: string;
  water: string;
  electric: string;
};

export type OwnerBillStatus =
  | "draft"
  | "issued"
  | "pending_slip"
  | "paid"
  | "overdue";

export type OwnerBill = {
  id: string;
  roomId: string;
  period: string;
  periodLabel: string;
  dueDate: string;
  status: OwnerBillStatus;
  rent: number;
  water: number;
  electric: number;
  common: number;
  waterUnits: number;
  electricUnits: number;
  lineSent?: boolean;
};

export type SlipStatus = "pending" | "approved" | "rejected";

export type PaymentSlip = {
  id: string;
  billId: string;
  roomId: string;
  roomCode?: string;
  tenantName: string;
  amount: number;
  billAmount: number;
  transferredAt: string;
  status: SlipStatus;
  rejectReason?: string;
};

export type OwnerAnnouncement = {
  id: string;
  title: string;
  body: string;
  date: string;
  pinned: boolean;
};

export type MonthlyRevenue = {
  month: string;
  label: string;
  amount: number;
};

export const defaultRates: UtilityRates = {
  waterPerUnit: 20,
  electricPerUnit: 5,
  commonFee: 200,
};

export const dormSettings = {
  lateFeePerDay: 50,
  promptPayId: "0812345678",
  promptPayName: "หอพักโดมิ",
};

const thaiNames = [
  "มินตรา วงศ์สุวรรณ",
  "กานต์ ศรีสุข",
  "ปวีณา ชูใจ",
  "ธีรพงศ์ แก้วมณี",
  "นภัสสร ตั้งตรง",
  "อรรถพล มีชัย",
  "สุชาดา พิพัฒน์",
  "วรเชษฐ์ คุ้มวงศ์",
  "จิรายุ สมบูรณ์",
  "พิมพ์ชนก วัฒนา",
  "ณัฐวุฒิ เกียรติกุล",
  "ศิริพร นาคทอง",
  "ประเสริฐ จันทร์เพ็ญ",
  "กมลชนก อินทรโชติ",
  "ชยพล รัตนาภรณ์",
  "อัญชลี ทองดี",
  "พงศกร เจริญสุข",
  "รุ่งนภา สายสมร",
  "เอกชัย บุญยัง",
  "มานะ ศิริวัฒน์",
  "ฐิติมา แสงจันทร์",
  "วิชัย พูลสวัสดิ์",
  "ลักษณ์นันท์ มหาวงศ์",
  "เกรียงศักดิ์ ทวีทรัพย์",
  "ดาริณี ชัยวัฒน์",
];

function shortName(full: string) {
  const parts = full.split(" ");
  return parts[0] ?? full;
}

function roomNumber(floor: number, index: number) {
  return `${floor}${String(index + 1).padStart(2, "0")}`;
}

function buildRooms(): Room[] {
  const rooms: Room[] = [];
  const statusOverrides: Record<string, RoomStatus> = {
    "A-305": "occupied",
    "A-201": "overdue",
    "B-102": "overdue",
    "A-104": "maintenance",
    "B-303": "maintenance",
    "B-205": "reserved",
    "A-101": "vacant",
    "B-301": "vacant",
    "A-203": "vacant",
  };

  for (const building of ["A", "B"] as BuildingCode[]) {
    for (let floor = 1; floor <= 3; floor += 1) {
      for (let index = 0; index < 5; index += 1) {
        const number = roomNumber(floor, index);
        const id = `${building}-${number}`;
        const code = id;
        const override = statusOverrides[id];
        const status: RoomStatus =
          override ??
          (index % 7 === 0 ? "vacant" : index % 11 === 0 ? "maintenance" : "occupied");
        const rent = floor === 1 ? 3800 : floor === 2 ? 4200 : 4500;
        rooms.push({
          id,
          code,
          number,
          building,
          floor,
          status,
          rent,
          tenantId: status === "vacant" || status === "reserved" ? null : `t-${id}`,
        });
      }
    }
  }
  return rooms;
}

export const seedRooms = buildRooms();

function buildTenants(rooms: Room[]): Tenant[] {
  const tenants: Tenant[] = [];
  let nameIndex = 0;

  for (const room of rooms) {
    if (!room.tenantId) continue;
    const name =
      room.id === "A-305"
        ? "มินตรา วงศ์สุวรรณ"
        : thaiNames[nameIndex % thaiNames.length]!;
    nameIndex += 1;
    const ends =
      room.number === "205"
        ? "2026-12-01"
        : room.number === "302"
          ? "2026-12-10"
          : room.id === "A-305"
            ? "2027-05-31"
            : "2027-03-31";

    tenants.push({
      id: room.tenantId,
      name,
      shortName: shortName(name),
      roomId: room.id,
      phone:
        room.id === "A-305"
          ? "081-234-5678"
          : `08${String((nameIndex * 17) % 10)}-${String(100 + nameIndex).slice(-3)}-${String(2000 + nameIndex).slice(-4)}`,
      lineLinked: room.id !== "B-201",
      contractStart: "2025-06-01",
      contractEnd: ends,
      deposit: room.rent * 2,
      nationalId: "1234567890123",
      emergencyName: "ญาติ " + shortName(name),
      emergencyPhone: "089-000-1234",
      documents: ["สำเนาบัตรประชาชน.pdf", "สัญญาเช่า.pdf"],
    });
  }
  return tenants;
}

export const seedTenants = buildTenants(seedRooms);

function meterBase(room: Room) {
  const seed = room.number.charCodeAt(0) * 100 + Number(room.number.slice(1));
  return {
    water: 1000 + (seed % 120),
    electric: 5000 + (seed % 400),
  };
}

export const seedMetersPrev: MeterSnapshot[] = seedRooms.map((room) => {
  const base = meterBase(room);
  return { roomId: room.id, water: base.water, electric: base.electric };
});

export const seedMetersCurrent: MeterSnapshot[] = seedRooms.map((room) => {
  const base = meterBase(room);
  if (room.id === "A-305") {
    return { roomId: room.id, water: base.water + 9, electric: base.electric + 128 };
  }
  const waterUse = 7 + (Number(room.number) % 5);
  const electricUse = 90 + (Number(room.number) % 40);
  return {
    roomId: room.id,
    water: base.water + waterUse,
    electric: base.electric + electricUse,
  };
});

/** ห้องที่ยังไม่ได้กรอกมิเตอร์รอบปัจจุบันในตัวอย่าง */
export const seedMeterIncompleteRoomIds = ["A-101", "B-301", "A-203"];

function buildBills(): OwnerBill[] {
  const bills: OwnerBill[] = [];
  const occupied = seedRooms.filter((r) => r.tenantId && r.status !== "reserved");

  for (const room of occupied) {
    const prev = seedMetersPrev.find((m) => m.roomId === room.id)!;
    const curr = seedMetersCurrent.find((m) => m.roomId === room.id)!;
    const waterUnits = Math.max(0, curr.water - prev.water);
    const electricUnits = Math.max(0, curr.electric - prev.electric);

    let status: OwnerBillStatus = "issued";
    if (room.id === "A-201" || room.id === "B-102") status = "overdue";
    if (room.id === "A-305") status = "pending_slip";
    if (room.status === "vacant") continue;

    bills.push({
      id: `${room.id}-${CURRENT_PERIOD}`,
      roomId: room.id,
      period: CURRENT_PERIOD,
      periodLabel: CURRENT_PERIOD_LABEL,
      dueDate: "2026-12-05",
      status,
      rent: room.rent,
      water: waterUnits * defaultRates.waterPerUnit,
      electric: electricUnits * defaultRates.electricPerUnit,
      common: defaultRates.commonFee,
      waterUnits,
      electricUnits,
    });
  }

  bills.push({
    id: `A-105-${PREVIOUS_PERIOD}`,
    roomId: "A-105",
    period: PREVIOUS_PERIOD,
    periodLabel: "ตุลาคม 2569",
    dueDate: "2026-11-05",
    status: "paid",
    rent: 3800,
    water: 160,
    electric: 580,
    common: 200,
    waterUnits: 8,
    electricUnits: 116,
  });

  return bills;
}

export const seedBills = buildBills();

export const seedSlips: PaymentSlip[] = [
  {
    id: "slip-1",
    billId: "A-305-2569-11",
    roomId: "A-305",
    tenantName: "มินตรา วงศ์สุวรรณ",
    amount: 5520,
    billAmount: 5520,
    transferredAt: "2026-11-14T20:15:00",
    status: "pending",
  },
  {
    id: "slip-2",
    billId: "A-202-2569-11",
    roomId: "A-202",
    tenantName: shortName(thaiNames[1]!),
    amount: 4580,
    billAmount: 4620,
    transferredAt: "2026-11-13T09:30:00",
    status: "pending",
  },
  {
    id: "slip-3",
    billId: "B-201-2569-11",
    roomId: "B-201",
    tenantName: shortName(thaiNames[2]!),
    amount: 4700,
    billAmount: 4700,
    transferredAt: "2026-11-12T18:05:00",
    status: "pending",
  },
  {
    id: "slip-4",
    billId: "A-105-2569-10",
    roomId: "A-105",
    tenantName: shortName(thaiNames[3]!),
    amount: 4740,
    billAmount: 4740,
    transferredAt: "2026-11-03T09:40:00",
    status: "approved",
  },
  {
    id: "slip-5",
    billId: "B-104-2569-11",
    roomId: "B-104",
    tenantName: shortName(thaiNames[4]!),
    amount: 4000,
    billAmount: 4180,
    transferredAt: "2026-11-10T11:00:00",
    status: "rejected",
    rejectReason: "ยอดไม่ตรง",
  },
  {
    id: "slip-6",
    billId: "A-302-2569-11",
    roomId: "A-302",
    tenantName: shortName(thaiNames[5]!),
    amount: 5020,
    billAmount: 5020,
    transferredAt: "2026-11-11T07:55:00",
    status: "approved",
  },
];

export const seedAnnouncements: OwnerAnnouncement[] = [
  {
    id: "water-shutdown",
    title: "ปิดน้ำชั่วคราว 18 พ.ย.",
    body: "วันอังคารที่ 18 พฤศจิกายน 2569 จะปิดน้ำทั้งอาคาร A เวลา 09:00–12:00",
    date: "2026-11-12",
    pinned: true,
  },
  {
    id: "quiet-hours",
    title: "ช่วงสอบ ช่วยกันเรื่องเสียง",
    body: "ระหว่าง 20–30 พฤศจิกายน งดเปิดเสียงดังในทางเดินหลัง 22:00",
    date: "2026-11-08",
    pinned: false,
  },
];

export const seedRevenue: MonthlyRevenue[] = [
  { month: "2569-06", label: "มิ.ย.", amount: 118400 },
  { month: "2569-07", label: "ก.ค.", amount: 121200 },
  { month: "2569-08", label: "ส.ค.", amount: 119800 },
  { month: "2569-09", label: "ก.ย.", amount: 122500 },
  { month: "2569-10", label: "ต.ค.", amount: 120900 },
  { month: "2569-11", label: "พ.ย.", amount: 85200 },
];

const NATIONAL_ID_PLACEHOLDER = "x-xxxx-xxxxx-xx-x";

export function maskNationalId(id: string) {
  const digits = id.replace(/\D/g, "");
  if (digits.length !== 13) {
    return NATIONAL_ID_PLACEHOLDER;
  }
  return `${digits[0]}-${digits.slice(1, 5)}-${digits.slice(5, 10)}-${digits.slice(10, 12)}-${digits[12]}`;
}

export function getRoom(id: string, rooms: Room[]) {
  return rooms.find((room) => room.id === id);
}

export function getTenantForRoom(roomId: string, tenants: Tenant[]) {
  return tenants.find((tenant) => tenant.roomId === roomId);
}

export function averageUtilityUse(roomId: string, kind: "water" | "electric") {
  const prev = seedMetersPrev.find((m) => m.roomId === roomId);
  const historical = seedBills.find((b) => b.roomId === roomId);
  if (kind === "water") return historical?.waterUnits ?? (prev ? 9 : 10);
  return historical?.electricUnits ?? 110;
}

export type OwnerState = {
  buildingFilter: BuildingFilter;
  rooms: Room[];
  tenants: Tenant[];
  metersPrev: MeterSnapshot[];
  meterDrafts: Record<string, MeterDraft>;
  meterRecorded: Record<string, boolean>;
  bills: OwnerBill[];
  slips: PaymentSlip[];
  announcements: OwnerAnnouncement[];
  rates: UtilityRates;
};

export function createInitialOwnerState(): OwnerState {
  const meterDrafts: Record<string, MeterDraft> = {};
  const meterRecorded: Record<string, boolean> = {};

  for (const room of seedRooms) {
    if (seedMeterIncompleteRoomIds.includes(room.id)) {
      meterDrafts[room.id] = { roomId: room.id, water: "", electric: "" };
      meterRecorded[room.id] = false;
      continue;
    }
    const curr = seedMetersCurrent.find((m) => m.roomId === room.id)!;
    meterDrafts[room.id] = {
      roomId: room.id,
      water: String(curr.water),
      electric: String(curr.electric),
    };
    meterRecorded[room.id] = true;
  }

  return {
    buildingFilter: "all",
    rooms: structuredClone(seedRooms),
    tenants: structuredClone(seedTenants),
    metersPrev: structuredClone(seedMetersPrev),
    meterDrafts,
    meterRecorded,
    bills: structuredClone(seedBills),
    slips: structuredClone(seedSlips),
    announcements: structuredClone(seedAnnouncements),
    rates: { ...defaultRates },
  };
}
