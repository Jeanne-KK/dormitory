export const dorm = {
  name: "หอพักโดมิ",
  shortName: "โดมิ",
};

export const tenant = {
  greetingName: "มินตรา",
  name: "มินตรา วงศ์สุวรรณ",
  room: "305",
  building: "อาคาร A",
  phone: "081-234-5678",
  phoneHref: "tel:+66812345678",
};

export const contract = {
  rent: 4500,
  deposit: 9000,
  startDate: "2026-06-01",
  endDate: "2027-05-31",
  noticeDays: 30,
  terms: [
    "ชำระค่าเช่า ค่าน้ำ และค่าไฟภายในวันที่ 5 ของเดือนถัดไป",
    "แจ้งย้ายออกล่วงหน้า 30 วัน",
    "มัดจำคืนหลังตรวจสภาพห้อง เมื่อไม่มีความเสียหายค้างชำระ",
  ],
};

export type BillItem = {
  label: string;
  detail?: string;
  amount: number;
};

type BillBase = {
  id: string;
  period: string;
  dueDate: string;
  items: BillItem[];
};

export type Bill =
  | (BillBase & { status: "unpaid" })
  | (BillBase & { status: "paid"; paidAt: string; method: string });

export const bills: Bill[] = [
  {
    id: "2569-11",
    period: "พฤศจิกายน 2569",
    dueDate: "2026-12-05",
    status: "unpaid",
    items: [
      { label: "ค่าเช่า", detail: "ห้อง 305", amount: 4500 },
      { label: "ค่าน้ำ", detail: "9 หน่วย × 20 บาท", amount: 180 },
      { label: "ค่าไฟ", detail: "128 หน่วย × 5 บาท", amount: 640 },
    ],
  },
  {
    id: "2569-10",
    period: "ตุลาคม 2569",
    dueDate: "2026-11-05",
    status: "paid",
    paidAt: "2026-11-03T09:40:00",
    method: "สลิป",
    items: [
      { label: "ค่าเช่า", detail: "ห้อง 305", amount: 4500 },
      { label: "ค่าน้ำ", detail: "8 หน่วย × 20 บาท", amount: 160 },
      { label: "ค่าไฟ", detail: "116 หน่วย × 5 บาท", amount: 580 },
    ],
  },
  {
    id: "2569-09",
    period: "กันยายน 2569",
    dueDate: "2026-10-05",
    status: "paid",
    paidAt: "2026-10-04T14:15:00",
    method: "สลิป",
    items: [
      { label: "ค่าเช่า", detail: "ห้อง 305", amount: 4500 },
      { label: "ค่าน้ำ", detail: "10 หน่วย × 20 บาท", amount: 200 },
      { label: "ค่าไฟ", detail: "122 หน่วย × 5 บาท", amount: 610 },
    ],
  },
  {
    id: "2569-08",
    period: "สิงหาคม 2569",
    dueDate: "2026-09-05",
    status: "paid",
    paidAt: "2026-09-02T11:05:00",
    method: "สลิป",
    items: [
      { label: "ค่าเช่า", detail: "ห้อง 305", amount: 4500 },
      { label: "ค่าน้ำ", detail: "7 หน่วย × 20 บาท", amount: 140 },
      { label: "ค่าไฟ", detail: "98 หน่วย × 5 บาท", amount: 490 },
    ],
  },
];

export type Announcement = {
  id: string;
  title: string;
  date: string;
  pinned: boolean;
  body: string[];
};

export const announcements: Announcement[] = [
  {
    id: "water-shutdown",
    title: "ปิดน้ำชั่วคราว 18 พ.ย.",
    date: "2026-11-12",
    pinned: true,
    body: [
      "วันอังคารที่ 18 พฤศจิกายน 2569 จะปิดน้ำทั้งอาคาร A เวลา 09:00–12:00 เพื่อซ่อมท่อหลัก",
      "เก็บน้ำไว้ใช้ระหว่างซ่อมได้ น้ำจะกลับมาเมื่อซ่อมเสร็จ",
    ],
  },
  {
    id: "quiet-hours",
    title: "ช่วงสอบ ช่วยกันเรื่องเสียง",
    date: "2026-11-08",
    pinned: false,
    body: [
      "ระหว่าง 20–30 พฤศจิกายน 2569 งดเปิดเสียงดังในทางเดินหลัง 22:00",
      "งานกลุ่มใช้ห้องส่วนกลางชั้น 1 ได้ถึง 21:30",
    ],
  },
  {
    id: "recycling",
    title: "ย้ายจุดทิ้งขยะรีไซเคิล",
    date: "2026-11-02",
    pinned: false,
    body: [
      "จุดทิ้งขวดและกระดาษย้ายไปริมรั้วด้านหลังอาคาร A",
      "ขยะทั่วไปยังทิ้งที่จุดเดิมของแต่ละชั้น",
    ],
  },
];

export type RuleGroup = {
  title: string;
  items: string[];
};

export const ruleGroups: RuleGroup[] = [
  {
    title: "ส่วนกลาง",
    items: [
      "ใช้ห้องซักผ้าได้ถึง 21:00 และนำผ้าออกเมื่อเครื่องหยุด",
      "ปิดไฟและแอร์เมื่อออกจากห้องส่วนกลาง",
      "ผู้เยี่ยมแจ้งชื่อที่ป้อมก่อนขึ้นห้อง และอยู่ได้ถึง 22:00",
    ],
  },
  {
    title: "ความสะอาดและขยะ",
    items: [
      "แยกขยะรีไซเคิลออกจากขยะทั่วไป",
      "ทิ้งขยะลงถังทุกวัน และไม่วางถุงไว้หน้าห้อง",
      "เก็บรองเท้าบนชั้นวางของห้องตัวเอง",
    ],
  },
  {
    title: "เพื่อนร่วมหอ",
    items: [
      "หลัง 22:00 ปิดเสียงลำโพงและการคุยเสียงดังในทางเดิน",
      "สูบบุหรี่ได้ที่จุดนอกอาคารเท่านั้น",
      "เลี้ยงสัตว์ในหอไม่ได้",
    ],
  },
  {
    title: "ค่าปรับ",
    items: [
      "คืนกุญแจช้ากว่ากำหนด วันละ 200 บาท",
      "สูบบุหรี่ในห้องหรือทางเดิน ปรับ 1,000 บาท",
      "กุญแจหาย ค่าทำใหม่ 300 บาท",
    ],
  },
];

export const moveOutReasons = [
  { value: "work", label: "ย้ายที่ทำงาน" },
  { value: "study", label: "จบการศึกษา" },
  { value: "relocate", label: "ย้ายไปอยู่ที่อื่น" },
  { value: "other", label: "อื่นๆ" },
] as const;

export function getBill(id: string) {
  return bills.find((bill) => bill.id === id);
}

export function getAnnouncement(id: string) {
  return announcements.find((item) => item.id === id);
}

export function billTotal(items: BillItem[]) {
  return items.reduce((sum, item) => sum + item.amount, 0);
}
