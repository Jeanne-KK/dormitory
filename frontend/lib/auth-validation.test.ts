import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  validateChangePassword,
  validateLogin,
  validateProfile,
  validateRegister,
} from "./auth-validation.ts";

describe("validateRegister", () => {
  it("accepts values that match the backend rules", () => {
    assert.deepEqual(validateRegister({ name: "  Ann  ", email: "a@b.com", password: "password123" }), {});
  });

  it("rejects a short name, bad email, and short password", () => {
    const errors = validateRegister({ name: "A", email: "not-email", password: "short" });
    assert.ok(errors.name);
    assert.ok(errors.email);
    assert.ok(errors.password);
  });
});

describe("validateLogin", () => {
  it("does not require a minimum password length", () => {
    assert.deepEqual(validateLogin({ email: "a@b.com", password: "x" }), {});
  });
});

describe("validateProfile", () => {
  it("allows an empty phone and rejects a phone that is too long", () => {
    assert.deepEqual(validateProfile({ name: "Ann", phone: "" }), {});
    const errors = validateProfile({ name: "Ann", phone: "1".repeat(33) });
    assert.ok(errors.phone);
  });
});

describe("validateChangePassword", () => {
  it("rejects a new password that matches the old one or is too short", () => {
    const same = validateChangePassword({ oldPassword: "password123", newPassword: "password123" });
    assert.ok(same.newPassword);
    const short = validateChangePassword({ oldPassword: "password123", newPassword: "short" });
    assert.ok(short.newPassword);
  });
});
