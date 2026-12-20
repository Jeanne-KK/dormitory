import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { computeRoomBill, computeUtilityCharge, meterUnits } from "./owner-billing.ts";

describe("meterUnits", () => {
  it("returns difference when current is greater", () => {
    assert.equal(meterUnits(100, 109), 9);
  });

  it("returns zero when current is lower", () => {
    assert.equal(meterUnits(100, 98), 0);
  });
});

describe("computeUtilityCharge", () => {
  it("multiplies units by rate", () => {
    assert.equal(computeUtilityCharge(9, 20), 180);
    assert.equal(computeUtilityCharge(128, 5), 640);
  });
});

describe("computeRoomBill", () => {
  const rates = { waterPerUnit: 20, electricPerUnit: 5, commonFee: 200 };

  it("matches tenant portal sample for room 305", () => {
    const bill = computeRoomBill({
      rent: 4500,
      waterPrev: 1100,
      waterCurrent: 1109,
      electricPrev: 5200,
      electricCurrent: 5328,
      rates,
    });
    assert.equal(bill.waterUnits, 9);
    assert.equal(bill.water, 180);
    assert.equal(bill.electricUnits, 128);
    assert.equal(bill.electric, 640);
    assert.equal(bill.total, 4500 + 180 + 640 + 200);
  });

  it("uses integers only", () => {
    const bill = computeRoomBill({
      rent: 3800,
      waterPrev: 50,
      waterCurrent: 58,
      electricPrev: 200,
      electricCurrent: 240,
      rates,
    });
    assert.equal(Number.isInteger(bill.total), true);
  });
});