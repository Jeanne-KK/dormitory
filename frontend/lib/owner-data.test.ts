import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { maskNationalId } from "./owner-data.ts";
import { billTotal, bills } from "./mock-data.ts";

describe("maskNationalId", () => {
  it("formats a 13-digit national id with hyphens", () => {
    assert.equal(maskNationalId("1234567890123"), "1-2345-67890-12-3");
  });

  it("formats a 13-digit id that includes hyphens or spaces", () => {
    assert.equal(maskNationalId("1-2345-67890-12-3"), "1-2345-67890-12-3");
    assert.equal(maskNationalId("1234567890123 "), "1-2345-67890-12-3");
  });

  it("returns a placeholder when the id is not exactly 13 digits", () => {
    assert.equal(maskNationalId(""), "x-xxxx-xxxxx-xx-x");
    assert.equal(maskNationalId("123456789012"), "x-xxxx-xxxxx-xx-x");
    assert.equal(maskNationalId("12345678901234"), "x-xxxx-xxxxx-xx-x");
    assert.equal(maskNationalId("1234-5678"), "x-xxxx-xxxxx-xx-x");
  });
});

describe("billTotal", () => {
  it("sums item amounts and returns zero for an empty list", () => {
    assert.equal(billTotal([]), 0);
    assert.equal(billTotal([{ label: "ค่าเช่า", amount: 4500 }]), 4500);
    assert.equal(
      billTotal([
        { label: "ค่าเช่า", amount: 4500 },
        { label: "ค่าน้ำ", amount: 180 },
        { label: "ค่าไฟ", amount: 640 },
      ]),
      5320,
    );
  });

  it("matches the seed tenant bills", () => {
    const unpaid = bills.find((bill) => bill.id === "2569-11");
    const paid = bills.find((bill) => bill.id === "2569-10");
    assert.ok(unpaid && paid);
    assert.equal(billTotal(unpaid.items), 5320);
    assert.equal(billTotal(paid.items), 5240);
  });
});
