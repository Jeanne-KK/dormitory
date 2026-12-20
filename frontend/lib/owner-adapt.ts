import type { ApiRoom } from "./owner-api.ts";
import { satangToBaht } from "./owner-api.ts";
import type { ApiContract } from "./contract-api.ts";
import type { Room, Tenant } from "./owner-data.ts";

/**
 * Maps one API room onto the UI Room shape. `tenantId` is joined in by the
 * caller from the active contracts.
 */
export function roomFromApi(api: ApiRoom, tenantId: string | null): Room {
  return {
    id: String(api.id),
    code: api.code,
    number: api.number,
    building: api.building_code,
    floor: api.floor,
    status: api.status,
    rent: satangToBaht(api.rent),
    tenantId,
  };
}

/**
 * Maps one active contract onto the Tenant UI shape. Tenant.id IS the
 * contract id, so room detail can end the contract through it.
 */
export function tenantFromContract(api: ApiContract): Tenant {
  const shortName = api.name.trim().split(/\s+/)[0] ?? api.name;
  return {
    id: String(api.id),
    name: api.name,
    shortName,
    roomId: String(api.room_id),
    phone: api.phone,
    lineLinked: false,
    contractStart: api.start_date,
    contractEnd: api.end_date,
    deposit: satangToBaht(api.deposit),
    nationalId: api.national_id ?? "",
    emergencyName: api.emergency_name ?? "",
    emergencyPhone: api.emergency_phone ?? "",
    documents: [],
  };
}
