import { apiRequest } from "./api-client.ts";

// Shapes mirror backend/internal/dto/contract.go. Money (deposit, rent) is
// satang; dates are "YYYY-MM-DD" strings.
export type ApiContractStatus = "active" | "ended";

export type ApiContract = {
  id: number;
  dorm_id: number;
  room_id: number;
  room_code: string;
  room_number: string;
  building_code: string;
  building_label: string;
  user_id: number | null;
  name: string;
  phone: string;
  national_id: string | null;
  emergency_name: string | null;
  emergency_phone: string | null;
  deposit: number;
  start_date: string;
  end_date: string;
  status: ApiContractStatus;
  ended_at: string | null;
  end_note: string | null;
  created_at: string;
  updated_at: string;
};

export type ApiContractsPage = {
  contracts: ApiContract[];
  page: number;
  page_size: number;
  total: number;
};

export type ApiCreateContractInput = {
  room_id: number;
  name: string;
  phone: string;
  national_id?: string;
  emergency_name?: string;
  emergency_phone?: string;
  deposit: number;
  start_date: string;
  end_date: string;
  email?: string;
};

export type ApiUpdateContractInput = {
  name?: string;
  phone?: string;
  national_id?: string;
  emergency_name?: string;
  emergency_phone?: string;
  end_date?: string;
};

export type ApiEndContractInput = {
  end_date: string;
  note?: string;
};

export type ApiMyContract = {
  contract: ApiContract;
  dorm: { id: number; name: string; short_name: string };
  room: {
    id: number;
    code: string;
    number: string;
    floor: number;
    rent: number;
    building_code: string;
    building_label: string;
  };
  settings: {
    notice_days: number;
    contract_terms: string;
    promptpay_id: string;
    promptpay_name: string;
  };
};

export async function fetchContracts(dormId: number, status?: string): Promise<ApiContract[]> {
  const params = new URLSearchParams({ page: "1", page_size: "100" });
  if (status) {
    params.set("status", status);
  }
  const res = await apiRequest<ApiContractsPage>(
    `/api/dorms/${dormId}/contracts?${params.toString()}`,
  );
  return res.contracts ?? [];
}

export async function createContract(
  dormId: number,
  input: ApiCreateContractInput,
): Promise<ApiContract> {
  return apiRequest<ApiContract>(`/api/dorms/${dormId}/contracts`, {
    method: "POST",
    body: input,
  });
}

export async function updateContract(
  dormId: number,
  contractId: number,
  input: ApiUpdateContractInput,
): Promise<ApiContract> {
  return apiRequest<ApiContract>(`/api/dorms/${dormId}/contracts/${contractId}`, {
    method: "PATCH",
    body: input,
  });
}

export async function endContract(
  dormId: number,
  contractId: number,
  input: ApiEndContractInput,
): Promise<ApiContract> {
  return apiRequest<ApiContract>(`/api/dorms/${dormId}/contracts/${contractId}/end`, {
    method: "POST",
    body: input,
  });
}

export async function fetchMyContract(): Promise<ApiMyContract> {
  return apiRequest<ApiMyContract>("/api/me/contract");
}
