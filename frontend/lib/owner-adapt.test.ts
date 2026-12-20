import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { ApiRoom } from "./owner-api.ts";
import type { ApiContract } from "./contract-api.ts";
import { roomFromApi, tenantFromContract } from "./owner-adapt.ts";

function apiRoom(overrides: Partial<ApiRoom> = {}): ApiRoom {
  return {
    id: 1,
    building_id: 10,
    building_code: "A",
    code: "A-101",
    number: "101",
    floor: 1,
    rent: 380000,
    status: "vacant",
    created_at: "2026-12-18T00:00:00Z",
    updated_at: "2026-12-18T00:00:00Z",
    ...overrides,
  };
}

function apiContract(overrides: Partial<ApiContract> = {}): ApiContract {
  return {
    id: 5,
    dorm_id: 1,
    room_id: 1,
    room_code: "A-101",
    room_number: "101",
    building_code: "A",
    building_label: "ตึก A",
    user_id: 9,
    name: "มินตรา วงศ์สุวรรณ",
    phone: "081-234-5678",
    national_id: "1234567890123",
    emergency_name: "ญาติ มินตรา",
    emergency_phone: "089-000-1234",
    deposit: 900000,
    start_date: "2026-06-01",
    end_date: "2027-05-31",
    status: "active",
    ended_at: null,
    end_note: null,
    created_at: "2026-06-01T00:00:00Z",
    updated_at: "2026-06-01T00:00:00Z",
    ...overrides,
  };
}

describe("roomFromApi", () => {
  it("maps an API room onto the UI shape with baht rent", () => {
    const room = roomFromApi(
      apiRoom({ id: 7, code: "B-305", number: "305", building_code: "B", floor: 3, rent: 450000 }),
      null,
    );
    assert.equal(room.id, "7");
    assert.equal(room.code, "B-305");
    assert.equal(room.number, "305");
    assert.equal(room.building, "B");
    assert.equal(room.floor, 3);
    assert.equal(room.rent, 4500);
    assert.equal(room.status, "vacant");
    assert.equal(room.tenantId, null);
  });

  it("keeps the joined tenant id", () => {
    const room = roomFromApi(apiRoom(), "5");
    assert.equal(room.tenantId, "5");
  });
});

describe("tenantFromContract", () => {
  it("maps an active contract onto the tenant UI shape", () => {
    const tenant = tenantFromContract(apiContract());
    assert.equal(tenant.id, "5");
    assert.equal(tenant.name, "มินตรา วงศ์สุวรรณ");
    assert.equal(tenant.shortName, "มินตรา");
    assert.equal(tenant.roomId, "1");
    assert.equal(tenant.deposit, 9000);
    assert.equal(tenant.contractStart, "2026-06-01");
    assert.equal(tenant.contractEnd, "2027-05-31");
    assert.equal(tenant.nationalId, "1234567890123");
    assert.equal(tenant.emergencyName, "ญาติ มินตรา");
  });

  it("falls back to placeholders for optional fields", () => {
    const tenant = tenantFromContract(
      apiContract({
        name: "กานต์",
        national_id: null,
        emergency_name: null,
        emergency_phone: null,
        deposit: 0,
      }),
    );
    assert.equal(tenant.shortName, "กานต์");
    assert.equal(tenant.nationalId, "");
    assert.equal(tenant.emergencyName, "");
    assert.equal(tenant.emergencyPhone, "");
    assert.equal(tenant.deposit, 0);
  });
});
