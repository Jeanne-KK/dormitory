export type ErrorResponseBody = {
  code?: string;
  message?: string;
  details?: Record<string, string>;
};

const codeMessages: Record<string, string> = {
  email_taken: "อีเมลนี้ถูกใช้แล้ว",
  invalid_credentials: "อีเมลหรือรหัสผ่านไม่ถูกต้อง",
  account_inactive: "บัญชีนี้ถูกปิดการใช้งาน",
  invalid_refresh: "เซสชันหมดอายุ กรุณาเข้าสู่ระบบใหม่",
  unauthorized: "กรุณาเข้าสู่ระบบ",
  validation_error: "ข้อมูลไม่ถูกต้อง",
  invalid_password: "รหัสผ่านปัจจุบันไม่ถูกต้อง",
  same_password: "รหัสผ่านใหม่ต้องต่างจากรหัสเดิม",
  invalid_role: "บทบาทไม่ถูกต้อง",
  not_found: "ไม่พบข้อมูล",
  last_admin: "ต้องเหลือผู้ดูแลระบบที่ใช้งานได้อย่างน้อย 1 คน",
  cannot_change_own_role: "ไม่สามารถเปลี่ยนบทบาทของตัวเองได้",
  cannot_deactivate_self: "ไม่สามารถปิดบัญชีของตัวเองได้",
  forbidden: "ไม่มีสิทธิ์ทำรายการนี้",
  internal_error: "เกิดข้อผิดพลาด กรุณาลองใหม่",
  room_not_vacant: "ห้องนี้ไม่ได้อยู่ในสถานะว่าง",
  room_number_taken: "เลขห้องนี้ถูกใช้แล้วในตึกเดียวกัน",
  building_code_taken: "รหัสตึกนี้ถูกใช้แล้ว",
  building_has_rooms: "ตึกนี้ยังมีห้องอยู่ ลบห้องก่อนจึงจะลบตึกได้",
  room_has_history: "ห้องนี้มีประวัติการใช้งาน จึงลบไม่ได้",
  occupied_not_assignable: "สถานะ 'มีผู้เช่า' ตั้งเองไม่ได้ ต้องสร้างสัญญา",
  room_has_active_contract: "ห้องนี้มีสัญญาที่ยังไม่จบอยู่แล้ว",
  user_already_linked: "บัญชีนี้ผูกกับสัญญาอื่นอยู่แล้ว",
  contract_not_active: "สัญญานี้จบไปแล้ว",
  invalid_link_email: "อีเมลนี้ใช้ผูกบัญชีไม่ได้",
  invalid_contract_status: "สถานะสัญญาไม่ถูกต้อง",
};

const fieldLabels: Record<string, string> = {
  name: "ชื่อ",
  email: "อีเมล",
  password: "รหัสผ่าน",
  oldpassword: "รหัสผ่านปัจจุบัน",
  old_password: "รหัสผ่านปัจจุบัน",
  newpassword: "รหัสผ่านใหม่",
  new_password: "รหัสผ่านใหม่",
  phone: "เบอร์โทร",
  role: "บทบาท",
};

export function mapErrorCode(code: string | undefined): string {
  if (code && codeMessages[code]) {
    return codeMessages[code];
  }
  return "เกิดข้อผิดพลาด กรุณาลองใหม่";
}

export function fieldLabel(field: string): string {
  return fieldLabels[field] ?? fieldLabels[field.toLowerCase()] ?? field;
}

export function mapDetailMessage(message: string): string {
  if (message === "is required") return "จำเป็นต้องกรอก";
  if (message === "must be a valid email") return "ต้องเป็นอีเมลที่ถูกต้อง";
  if (message.startsWith("must be at least")) return "สั้นเกินไป";
  if (message.startsWith("must be at most")) return "ยาวเกินไป";
  if (message === "is invalid") return "ไม่ถูกต้อง";
  return message;
}

export function formatApiError(body: ErrorResponseBody | null | undefined, status?: number): string {
  if (status === 401 && (!body?.code || body.code === "unauthorized")) {
    return mapErrorCode(body?.code ?? "unauthorized");
  }
  const base = mapErrorCode(body?.code);
  const details = body?.details;
  if (!details || Object.keys(details).length === 0) {
    return base;
  }
  const parts = Object.entries(details).map(([field, message]) => `${fieldLabel(field)}: ${mapDetailMessage(message)}`);
  return `${base} (${parts.join(", ")})`;
}

export class ApiError extends Error {
  code: string;
  status: number;
  details?: Record<string, string>;

  constructor(message: string, options: { code?: string; status: number; details?: Record<string, string> }) {
    super(message);
    this.name = "ApiError";
    this.code = options.code ?? "internal_error";
    this.status = options.status;
    this.details = options.details;
  }
}
