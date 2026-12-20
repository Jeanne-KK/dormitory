export const MIN_NAME_LEN = 2;
export const MAX_NAME_LEN = 100;
export const MAX_PHONE_LEN = 32;
export const MIN_PASSWORD_LEN = 8;
export const MAX_PASSWORD_LEN = 128;
export const MAX_EMAIL_LEN = 255;

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export type FieldErrors = Record<string, string>;

export function trimValue(value: string): string {
  return value.trim();
}

export function validateName(name: string, required: boolean): string | undefined {
  const value = trimValue(name);
  if (!value) {
    return required ? "จำเป็นต้องกรอก" : undefined;
  }
  if (value.length < MIN_NAME_LEN || value.length > MAX_NAME_LEN) {
    return "ชื่อต้องยาว 2 ถึง 100 ตัวอักษร";
  }
  return undefined;
}

export function validateEmail(email: string): string | undefined {
  const value = trimValue(email).toLowerCase();
  if (!value) return "จำเป็นต้องกรอก";
  if (value.length > MAX_EMAIL_LEN || !EMAIL_RE.test(value)) {
    return "ต้องเป็นอีเมลที่ถูกต้อง";
  }
  return undefined;
}

export function validatePassword(password: string, options: { required?: boolean; minLength?: number } = {}): string | undefined {
  const required = options.required ?? true;
  const minLength = options.minLength ?? MIN_PASSWORD_LEN;
  if (!password) {
    return required ? "จำเป็นต้องกรอก" : undefined;
  }
  if (password.length < minLength) {
    return `รหัสผ่านต้องยาวอย่างน้อย ${minLength} ตัวอักษร`;
  }
  if (password.length > MAX_PASSWORD_LEN) {
    return "รหัสผ่านยาวเกินไป";
  }
  return undefined;
}

export function validatePhone(phone: string): string | undefined {
  const value = trimValue(phone);
  if (!value) return undefined;
  if (value.length > MAX_PHONE_LEN) {
    return "เบอร์โทรต้องไม่เกิน 32 ตัวอักษร";
  }
  return undefined;
}

export function validateRegister(input: { name: string; email: string; password: string }): FieldErrors {
  const errors: FieldErrors = {};
  const name = validateName(input.name, true);
  const email = validateEmail(input.email);
  const password = validatePassword(input.password, { minLength: MIN_PASSWORD_LEN });
  if (name) errors.name = name;
  if (email) errors.email = email;
  if (password) errors.password = password;
  return errors;
}

export function validateLogin(input: { email: string; password: string }): FieldErrors {
  const errors: FieldErrors = {};
  const email = validateEmail(input.email);
  // Login on the backend only caps length; it does not require a minimum.
  const password = validatePassword(input.password, { minLength: 1 });
  if (email) errors.email = email;
  if (password) errors.password = password;
  return errors;
}

export function validateProfile(input: { name: string; phone: string }): FieldErrors {
  const errors: FieldErrors = {};
  const name = validateName(input.name, true);
  const phone = validatePhone(input.phone);
  if (name) errors.name = name;
  if (phone) errors.phone = phone;
  return errors;
}

export function validateChangePassword(input: { oldPassword: string; newPassword: string }): FieldErrors {
  const errors: FieldErrors = {};
  const oldPassword = validatePassword(input.oldPassword, { minLength: 1 });
  const newPassword = validatePassword(input.newPassword, { minLength: MIN_PASSWORD_LEN });
  if (oldPassword) errors.oldPassword = oldPassword;
  if (newPassword) errors.newPassword = newPassword;
  if (!errors.newPassword && input.oldPassword && input.oldPassword === input.newPassword) {
    errors.newPassword = "รหัสผ่านใหม่ต้องต่างจากรหัสเดิม";
  }
  return errors;
}
