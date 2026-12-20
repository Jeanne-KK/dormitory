import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { formatApiError, mapDetailMessage, mapErrorCode } from "./api-errors.ts";

describe("mapErrorCode", () => {
  it("maps known backend codes to Thai messages", () => {
    assert.equal(mapErrorCode("email_taken"), "อีเมลนี้ถูกใช้แล้ว");
    assert.equal(mapErrorCode("invalid_credentials"), "อีเมลหรือรหัสผ่านไม่ถูกต้อง");
    assert.equal(mapErrorCode("account_inactive"), "บัญชีนี้ถูกปิดการใช้งาน");
    assert.equal(mapErrorCode("invalid_password"), "รหัสผ่านปัจจุบันไม่ถูกต้อง");
    assert.equal(mapErrorCode("same_password"), "รหัสผ่านใหม่ต้องต่างจากรหัสเดิม");
  });

  it("falls back for an unknown code", () => {
    assert.equal(mapErrorCode("something_else"), "เกิดข้อผิดพลาด กรุณาลองใหม่");
    assert.equal(mapErrorCode(undefined), "เกิดข้อผิดพลาด กรุณาลองใหม่");
  });
});

describe("formatApiError", () => {
  it("includes translated field details for validation errors", () => {
    const message = formatApiError({
      code: "validation_error",
      message: "invalid request body",
      details: { email: "must be a valid email", password: "must be at least 8 characters" },
    });
    assert.equal(message, "ข้อมูลไม่ถูกต้อง (อีเมล: ต้องเป็นอีเมลที่ถูกต้อง, รหัสผ่าน: สั้นเกินไป)");
  });

  it("does not leak the raw backend message when there are no details", () => {
    const message = formatApiError({ code: "invalid_credentials", message: "invalid email or password" });
    assert.equal(message, "อีเมลหรือรหัสผ่านไม่ถูกต้อง");
  });
});

describe("mapDetailMessage", () => {
  it("translates validator phrases", () => {
    assert.equal(mapDetailMessage("is required"), "จำเป็นต้องกรอก");
    assert.equal(mapDetailMessage("must be at most 32 characters"), "ยาวเกินไป");
  });
});
