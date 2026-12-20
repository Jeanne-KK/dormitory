import { apiFileRequest, apiRequest } from "./api-client.ts";

// Shapes mirror backend/internal/dto/billing.go. Money (fees, total,
// amount) is satang; dates are "YYYY-MM-DD"; periods are "YYYY-MM".

export type ApiBillStatus = "issued" | "pending_slip" | "paid";
export type ApiSlipStatus = "pending" | "approved" | "rejected";

export type ApiLatestSlip = {
  id: number;
  status: ApiSlipStatus;
  reject_reason: string | null;
  transferred_at: string | null;
};

export type ApiBill = {
  id: number;
  dorm_id: number;
  room_id: number;
  room_code: string;
  room_number: string;
  building_code: string;
  contract_id: number;
  tenant_name: string;
  period: string;
  due_date: string;
  status: ApiBillStatus;
  rent: number;
  water_fee: number;
  electric_fee: number;
  common_fee: number;
  late_fee: number;
  total: number;
  water_units: number;
  electric_units: number;
  overdue: boolean;
  paid_at: string | null;
  latest_slip: ApiLatestSlip | null;
  created_at: string;
  updated_at: string;
};

export type ApiBillsPage = {
  bills: ApiBill[];
  page: number;
  page_size: number;
  total: number;
};

export type ApiMeterRoomEntry = {
  room_id: number;
  room_code: string;
  room_number: string;
  building_code: string;
  building_label: string;
  floor: number;
  rent: number;
  room_status: string;
  tenant_name: string;
  water_prev: number;
  electric_prev: number;
  water_current: number | null;
  electric_current: number | null;
  recorded: boolean;
};

export type ApiMeterStatus = {
  period: string;
  rooms: ApiMeterRoomEntry[];
};

export type ApiMeterReading = {
  id: number;
  room_id: number;
  room_code: string;
  room_number: string;
  building_code: string;
  period: string;
  water: number;
  electric: number;
  created_at: string;
  updated_at: string;
};

export type ApiSlip = {
  id: number;
  bill_id: number;
  room_id: number;
  room_code: string;
  room_number: string;
  tenant_name: string;
  bill_period: string;
  bill_status: ApiBillStatus;
  amount: number;
  file_name: string;
  transferred_at: string | null;
  status: ApiSlipStatus;
  reject_reason: string | null;
  created_at: string;
  updated_at: string;
};

export type ApiSlipsPage = {
  slips: ApiSlip[];
  page: number;
  page_size: number;
  total: number;
};

export type ApiIssueBillsResult = {
  period: string;
  bills: ApiBill[];
  skipped: { room_id: number; room_code: string; reason: string }[];
};

export type SaveMetersInput = {
  period: string;
  readings: { room_id: number; water: number; electric: number }[];
};

export type IssueBillsInput = {
  period: string;
  room_ids: number[];
  due_date?: string;
};

export async function fetchMeterStatus(dormId: number, period: string): Promise<ApiMeterStatus> {
  return apiRequest<ApiMeterStatus>(
    `/api/dorms/${dormId}/meters?period=${encodeURIComponent(period)}`,
  );
}

export async function saveMeters(
  dormId: number,
  input: SaveMetersInput,
): Promise<{ readings: ApiMeterReading[] }> {
  return apiRequest<{ readings: ApiMeterReading[] }>(`/api/dorms/${dormId}/meters`, {
    method: "POST",
    body: input,
  });
}

export async function issueBills(
  dormId: number,
  input: IssueBillsInput,
): Promise<ApiIssueBillsResult> {
  return apiRequest<ApiIssueBillsResult>(`/api/dorms/${dormId}/bills`, {
    method: "POST",
    body: input,
  });
}

export async function fetchDormBills(
  dormId: number,
  query: { period?: string; status?: string } = {},
): Promise<ApiBill[]> {
  const params = new URLSearchParams({ page: "1", page_size: "100" });
  if (query.period) {
    params.set("period", query.period);
  }
  if (query.status) {
    params.set("status", query.status);
  }
  const res = await apiRequest<ApiBillsPage>(
    `/api/dorms/${dormId}/bills?${params.toString()}`,
  );
  return res.bills ?? [];
}

export async function fetchSlips(dormId: number, status?: string): Promise<ApiSlip[]> {
  const params = new URLSearchParams({ page: "1", page_size: "100" });
  if (status) {
    params.set("status", status);
  }
  const res = await apiRequest<ApiSlipsPage>(
    `/api/dorms/${dormId}/slips?${params.toString()}`,
  );
  return res.slips ?? [];
}

export async function reviewSlip(
  dormId: number,
  slipId: number,
  action: "approve" | "reject",
  rejectReason?: string,
): Promise<ApiSlip> {
  return apiRequest<ApiSlip>(`/api/dorms/${dormId}/slips/${slipId}`, {
    method: "PATCH",
    body: {
      action,
      reject_reason: rejectReason,
    },
  });
}

export async function fetchSlipImage(dormId: number, slipId: number): Promise<Blob> {
  return apiFileRequest(`/api/dorms/${dormId}/slips/${slipId}/file`);
}

// ---- tenant endpoints ----

export async function fetchMyBills(): Promise<ApiBill[]> {
  const res = await apiRequest<ApiBillsPage>("/api/me/bills?page=1&page_size=100");
  return res.bills ?? [];
}

export async function fetchMyBill(billId: number): Promise<ApiBill> {
  return apiRequest<ApiBill>(`/api/me/bills/${billId}`);
}

export async function submitMySlip(
  billId: number,
  file: File,
  transferredAt?: string,
): Promise<ApiSlip> {
  const form = new FormData();
  form.append("file", file);
  if (transferredAt) {
    form.append("transferred_at", transferredAt);
  }
  return apiRequest<ApiSlip>(`/api/me/bills/${billId}/slip`, {
    method: "POST",
    body: form,
  });
}

export async function fetchMySlipImage(billId: number): Promise<Blob> {
  return apiFileRequest(`/api/me/bills/${billId}/slip/file`);
}
