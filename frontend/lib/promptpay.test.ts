import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { buildPromptPayPayload, crc16 } from "./promptpay.ts";

// Vectors from dtinth/promptpay-qr's test suite (MIT).
describe("buildPromptPayPayload", () => {
  it("builds a static QR for a local phone number", () => {
    assert.equal(
      buildPromptPayPayload("0801234567", null),
      "00020101021129370016A000000677010111011300668012345675802TH530376463046197",
    );
  });

  it("sanitizes dashes in phone numbers", () => {
    assert.equal(
      buildPromptPayPayload("080-123-4567", null),
      "00020101021129370016A000000677010111011300668012345675802TH530376463046197",
    );
  });

  it("converts a +66 prefixed phone number", () => {
    assert.equal(
      buildPromptPayPayload("+66-89-123-4567", null),
      "00020101021129370016A000000677010111011300668912345675802TH5303764630429C1",
    );
  });

  it("builds a QR for a 13-digit national id", () => {
    assert.equal(
      buildPromptPayPayload("1111111111111", null),
      "00020101021129370016A000000677010111021311111111111115802TH530376463047B5A",
    );
  });

  it("sanitizes dashed national ids", () => {
    assert.equal(
      buildPromptPayPayload("1-1111-11111-11-1", null),
      "00020101021129370016A000000677010111021311111111111115802TH530376463047B5A",
    );
  });

  it("builds a dynamic QR with an amount", () => {
    assert.equal(
      buildPromptPayPayload("000-000-0000", 4.22),
      "00020101021229370016A000000677010111011300660000000005802TH530376454044.226304E469",
    );
  });

  it("formats whole-baht amounts with two decimals", () => {
    const payload = buildPromptPayPayload("0812345678", 5520);
    assert.ok(payload.includes("54075520.00"));
    assert.ok(payload.startsWith("000201010212"));
  });
});

describe("crc16", () => {
  it("computes CRC-16/CCITT-FALSE over ASCII text", () => {
    // Standard check value for the ASCII string "123456789".
    assert.equal(crc16("123456789"), 0x29b1);
  });
});
