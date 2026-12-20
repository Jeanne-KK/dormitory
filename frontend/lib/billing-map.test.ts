import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { ApiBill, ApiMeterRoomEntry, ApiSlip } from "./billing-api.ts";
import {
  billFromApi,
  billItems,
  currentPeriod,
  formatPeriodLabel,
  meterStateFromApi,
  slipFromApi,
  tenantEffectiveStatus,
} from "./billing-map.ts";

function apiBill(overrides: Partial<ApiBill> = {}): ApiBill {
  return {
    id: 3,
    dorm_id: 1,
    room_id: 5,
    room_code: "A-305",
    room_number: "305",
    building_code: "A",
    contract_id: 9,
    tenant_name: "สมชาย ใจดี",
    period: "2026-12",
    due_date: "2027-01-05",
    status: "issued",
    rent: 450000,
    water_fee: 18000,
    electric_fee: 64000,
    common_fee: 20000,
    late_fee: 0,
    total: 552000,
    water_units: 9,
    electric_units: 128,
    overdue: false,
    paid_at: null,
    latest_slip: null,
    created_at: "2026-12-18T00:00:00Z",
    updated_at: "2026-12-18T00:00:00Z",
    ...overrides,
  };
}

describe("formatPeriodLabel", () => {
  it("renders Thai month names in the Buddhist era", () => {
    assert.equal(formatPeriodLabel("2026-12"), "ธันวาคม 2569");
    assert.equal(formatPeriodLabel("2026-01"), "มกราคม 2569");
    assert.equal(formatPeriodLabel("2025-07"), "กรกฎาคม 2568");
  });

  it("falls back to the raw string for invalid periods", () => {
    assert.equal(formatPeriodLabel("2026-13"), "2026-13");
    assert.equal(formatPeriodLabel("abc"), "abc");
  });
});

describe("currentPeriod", () => {
  it("formats the local year and month", () => {
    assert.equal(currentPeriod(new Date(2026, 11, 18)), "2026-12");
    assert.equal(currentPeriod(new Date(2027, 0, 1)), "2027-01");
    assert.equal(currentPeriod(new Date(2026, 0, 31)), "2026-01");
  });
});

describe("billFromApi", () => {
  it("maps satang money fields to baht and keeps the period label", () => {
    const bill = billFromApi(apiBill());
    assert.equal(bill.id, "3");
    assert.equal(bill.roomId, "5");
    assert.equal(bill.period, "2026-12");
    assert.equal(bill.periodLabel, "ธันวาคม 2569");
    assert.equal(bill.rent, 4500);
    assert.equal(bill.water, 180);
    assert.equal(bill.electric, 640);
    assert.equal(bill.common, 200);
    assert.equal(bill.status, "issued");
  });

  it("shows an overdue issued bill as overdue", () => {
    assert.equal(billFromApi(apiBill({ overdue: true })).status, "overdue");
    assert.equal(billFromApi(apiBill({ overdue: true, status: "paid" })).status, "paid");
    assert.equal(billFromApi(apiBill({ status: "pending_slip" })).status, "pending_slip");
  });
});

describe("slipFromApi", () => {
  it("maps the slip shape with baht amounts", () => {
    const slip = slipFromApi({
      id: 11,
      bill_id: 3,
      room_id: 5,
      room_code: "A-305",
      room_number: "305",
      tenant_name: "สมชาย ใจดี",
      bill_period: "2026-12",
      bill_status: "pending_slip",
      amount: 552000,
      file_name: "slip.png",
      transferred_at: "2026-12-18T20:15:00Z",
      status: "pending",
      reject_reason: null,
      created_at: "2026-12-18T20:16:00Z",
      updated_at: "2026-12-18T20:16:00Z",
    } satisfies ApiSlip);
    assert.equal(slip.id, "11");
    assert.equal(slip.billId, "3");
    assert.equal(slip.roomId, "5");
    assert.equal(slip.amount, 5520);
    assert.equal(slip.status, "pending");
    assert.equal(slip.rejectReason, undefined);
  });
});

describe("meterStateFromApi", () => {
  it("builds prev/draft/recorded state per room", () => {
    const state = meterStateFromApi([
      {
        room_id: 5,
        room_code: "A-305",
        room_number: "305",
        building_code: "A",
        building_label: "ตึก A",
        floor: 3,
        rent: 450000,
        room_status: "occupied",
        tenant_name: "สมชาย",
        water_prev: 1000,
        electric_prev: 5000,
        water_current: 1009,
        electric_current: 5128,
        recorded: true,
      },
      {
        room_id: 6,
        room_code: "A-101",
        room_number: "101",
        building_code: "A",
        building_label: "ตึก A",
        floor: 1,
        rent: 380000,
        room_status: "vacant",
        tenant_name: "",
        water_prev: 0,
        electric_prev: 0,
        water_current: null,
        electric_current: null,
        recorded: false,
      },
    ] satisfies ApiMeterRoomEntry[]);
    assert.deepEqual(state.metersPrev, [
      { roomId: "5", water: 1000, electric: 5000 },
      { roomId: "6", water: 0, electric: 0 },
    ]);
    assert.deepEqual(state.meterDrafts["5"], { roomId: "5", water: "1009", electric: "5128" });
    assert.deepEqual(state.meterDrafts["6"], { roomId: "6", water: "", electric: "" });
    assert.equal(state.meterRecorded["5"], true);
    assert.equal(state.meterRecorded["6"], false);
  });
});

describe("tenantEffectiveStatus", () => {
  it("derives the tenant-facing status", () => {
    assert.equal(tenantEffectiveStatus(apiBill()), "unpaid");
    assert.equal(tenantEffectiveStatus(apiBill({ status: "pending_slip" })), "pending_review");
    assert.equal(tenantEffectiveStatus(apiBill({ status: "paid" })), "paid");
    assert.equal(tenantEffectiveStatus(apiBill({ overdue: true })), "overdue");
    assert.equal(tenantEffectiveStatus(apiBill({ overdue: true, status: "paid" })), "paid");
  });
});

describe("billItems", () => {
  it("builds item lines with units and skips zero fees", () => {
    const items = billItems(apiBill());
    assert.deepEqual(items, [
      { label: "ค่าเช่า", detail: "ห้อง 305", amount: 4500 },
      { label: "ค่าน้ำ", detail: "9 หน่วย", amount: 180 },
      { label: "ค่าไฟ", detail: "128 หน่วย", amount: 640 },
      { label: "ค่าส่วนกลาง", amount: 200 },
    ]);
  });

  it("omits utility lines when units are zero and adds late fee", () => {
    const items = billItems(
      apiBill({ water_units: 0, electric_units: 0, water_fee: 0, electric_fee: 0, late_fee: 5000 }),
    );
    assert.deepEqual(items, [
      { label: "ค่าเช่า", detail: "ห้อง 305", amount: 4500 },
      { label: "ค่าส่วนกลาง", amount: 200 },
      { label: "ค่าปรับล่าช้า", amount: 50 },
    ]);
  });
});
