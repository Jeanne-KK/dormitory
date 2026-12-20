import { apiRequest } from "./api-client.ts";

// Backend stores money as integer satang (1 baht = 100 satang) while the UI
// works in baht. Convert at this boundary only.
export function satangToBaht(satang: number): number {
  return satang / 100;
}

export function bahtToSatang(baht: number): number {
  return Math.round(baht * 100);
}

// API response shapes mirror backend/internal/dto/dorm.go. Money fields are
// satang; convert with the helpers above before using them in the UI.
export type ApiRoomStatus = "vacant" | "occupied" | "maintenance" | "reserved";

export type ApiDorm = {
  id: number;
  name: string;
  short_name: string;
  owner_id: number;
  created_at: string;
  updated_at: string;
};

export type ApiDormsPage = {
  dorms: ApiDorm[];
  page: number;
  page_size: number;
  total: number;
};

export type ApiBuilding = {
  id: number;
  dorm_id: number;
  code: string;
  label: string;
  sort_order: number;
  created_at: string;
  updated_at: string;
};

export type ApiRoom = {
  id: number;
  building_id: number;
  building_code: string;
  code: string;
  number: string;
  floor: number;
  rent: number;
  status: ApiRoomStatus;
  created_at: string;
  updated_at: string;
};

export type ApiDormSettings = {
  dorm_id: number;
  water_per_unit: number;
  electric_per_unit: number;
  common_fee: number;
  late_fee_per_day: number;
  promptpay_id: string;
  promptpay_name: string;
  notice_days: number;
  contract_terms: string;
  updated_at: string;
};

export type ApiCreateRoomInput = {
  building_id: number;
  number: string;
  floor: number;
  rent: number;
  status?: string;
};

export type ApiUpdateRoomInput = {
  number?: string;
  floor?: number;
  rent?: number;
  status?: string;
};

export type ApiUpdateDormInput = {
  name?: string;
  short_name?: string;
};

export type ApiUpdateSettingsInput = {
  water_per_unit: number;
  electric_per_unit: number;
  common_fee: number;
  late_fee_per_day: number;
  promptpay_id: string;
  promptpay_name: string;
  notice_days: number;
  contract_terms: string;
};

export async function fetchDorms(): Promise<ApiDorm[]> {
  const page = await apiRequest<ApiDormsPage>("/api/dorms?page=1&page_size=100");
  return page.dorms ?? [];
}

export async function fetchBuildings(dormId: number): Promise<ApiBuilding[]> {
  const res = await apiRequest<{ buildings: ApiBuilding[] }>(`/api/dorms/${dormId}/buildings`);
  return res.buildings ?? [];
}

export async function fetchRooms(dormId: number): Promise<ApiRoom[]> {
  const res = await apiRequest<{ rooms: ApiRoom[] }>(`/api/dorms/${dormId}/rooms`);
  return res.rooms ?? [];
}

export async function fetchSettings(dormId: number): Promise<ApiDormSettings> {
  return apiRequest<ApiDormSettings>(`/api/dorms/${dormId}/settings`);
}

export async function createRoom(dormId: number, input: ApiCreateRoomInput): Promise<ApiRoom> {
  return apiRequest<ApiRoom>(`/api/dorms/${dormId}/rooms`, { method: "POST", body: input });
}

export async function updateRoom(
  dormId: number,
  roomId: number,
  input: ApiUpdateRoomInput,
): Promise<ApiRoom> {
  return apiRequest<ApiRoom>(`/api/dorms/${dormId}/rooms/${roomId}`, { method: "PATCH", body: input });
}

export async function updateDorm(dormId: number, input: ApiUpdateDormInput): Promise<ApiDorm> {
  return apiRequest<ApiDorm>(`/api/dorms/${dormId}`, { method: "PATCH", body: input });
}

export async function updateSettings(
  dormId: number,
  input: ApiUpdateSettingsInput,
): Promise<ApiDormSettings> {
  return apiRequest<ApiDormSettings>(`/api/dorms/${dormId}/settings`, { method: "PUT", body: input });
}
