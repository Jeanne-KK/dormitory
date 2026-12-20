"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { useAuth } from "@/components/auth-provider";
import { computeRoomBill } from "@/lib/owner-billing";
import {
  type OwnerAnnouncement,
  type OwnerBill,
  type OwnerState,
  type BuildingFilter,
  type MeterDraft,
  type Room,
  type Tenant,
  getRoom,
  seedAnnouncements,
} from "@/lib/owner-data";
import { daysBetween, parseMeterValue } from "@/lib/owner-utils";
import { roomFromApi, tenantFromContract } from "@/lib/owner-adapt";
import {
  createContract as apiCreateContract,
  endContract as apiEndContract,
  fetchContracts,
  type ApiCreateContractInput,
} from "@/lib/contract-api";
import {
  bahtToSatang,
  satangToBaht,
  createRoom as apiCreateRoom,
  fetchBuildings,
  fetchDorms,
  fetchRooms,
  fetchSettings,
  updateDorm as apiUpdateDorm,
  updateRoom as apiUpdateRoom,
  updateSettings as apiUpdateSettings,
} from "@/lib/owner-api";
import {
  fetchDormBills,
  fetchMeterStatus,
  fetchSlips,
  issueBills as apiIssueBills,
  reviewSlip as apiReviewSlip,
  saveMeters as apiSaveMeters,
  type ApiBill,
} from "@/lib/billing-api";
import { billFromApi, currentPeriod, formatPeriodLabel, slipFromApi } from "@/lib/billing-map";
import { toInputDate } from "@/lib/format";

export type OwnerBuilding = { id: number; code: string; label: string };

export type OwnerDormInfo = { id: number; name: string; shortName: string };

/** Dorm settings kept in baht for the UI; the API round-trips satang. */
export type OwnerSettingsInfo = {
  lateFeePerDay: number;
  promptPayId: string;
  promptPayName: string;
  noticeDays: number;
  contractTerms: string;
};

export type OwnerSettingsInput = {
  name: string;
  shortName: string;
  waterPerUnit: number;
  electricPerUnit: number;
  commonFee: number;
  lateFeePerDay: number;
  promptPayId: string;
  promptPayName: string;
  noticeDays: number;
  contractTerms: string;
};

export type CreateRoomInput = {
  buildingId: number;
  number: string;
  floor: number;
  rent: number;
  status: string;
};

export type UpdateRoomInput = {
  number?: string;
  floor?: number;
  rent?: number;
  status?: string;
};

export type CreateContractInput = {
  roomId: string;
  name: string;
  phone: string;
  nationalId?: string;
  emergencyName?: string;
  emergencyPhone?: string;
  deposit: number;
  startDate: string;
  endDate: string;
  email?: string;
};

export type IssueBillsResult = {
  created: number;
  total: number;
  skipped: { roomId: string; roomCode: string; reason: string }[];
};

type OwnerLoadStatus = "loading" | "ready" | "error";

type OwnerData = OwnerState & {
  dorm: OwnerDormInfo | null;
  buildings: OwnerBuilding[];
  dormSettings: OwnerSettingsInfo;
  meterPeriod: string;
  today: string;
};

type OwnerContextValue = OwnerData & {
  loadStatus: OwnerLoadStatus;
  loadError: string | null;
  reload: () => Promise<void>;
  saving: boolean;
  setBuildingFilter: (filter: BuildingFilter) => void;
  updateMeterDraft: (roomId: string, field: "water" | "electric", value: string) => void;
  saveMeters: (roomIds: string[]) => Promise<number>;
  previewBillForRoom: (roomId: string) => OwnerBill | null;
  issueBills: (roomIds: string[]) => Promise<IssueBillsResult>;
  approveSlip: (slipId: string) => Promise<void>;
  rejectSlip: (slipId: string, reason: string) => Promise<void>;
  addAnnouncement: (input: Omit<OwnerAnnouncement, "id" | "date">) => void;
  setRoomStatus: (roomId: string, status: Room["status"]) => Promise<void>;
  vacantRoom: (roomId: string) => Promise<void>;
  createContract: (input: CreateContractInput) => Promise<void>;
  endContract: (contractId: string, input: { endDate?: string; note?: string }) => Promise<void>;
  createRoom: (input: CreateRoomInput) => Promise<void>;
  updateRoom: (roomId: string, input: UpdateRoomInput) => Promise<void>;
  saveSettings: (input: OwnerSettingsInput) => Promise<void>;
  filteredRooms: Room[];
  pendingSlipCount: number;
  overdueOutstanding: number;
  vacantCount: number;
  occupancyRate: number;
  monthRevenue: number;
  monthExpected: number;
  contractEndingSoon: Tenant[];
};

const OwnerContext = createContext<OwnerContextValue | null>(null);

function emptyOwnerData(): OwnerData {
  return {
    buildingFilter: "all",
    rooms: [],
    tenants: [],
    metersPrev: [],
    meterDrafts: {},
    meterRecorded: {},
    bills: [],
    slips: [],
    announcements: structuredClone(seedAnnouncements),
    rates: { waterPerUnit: 0, electricPerUnit: 0, commonFee: 0 },
    dorm: null,
    buildings: [],
    dormSettings: {
      lateFeePerDay: 0,
      promptPayId: "",
      promptPayName: "",
      noticeDays: 30,
      contractTerms: "",
    },
    meterPeriod: "",
    today: "",
  };
}

/** Default due date: the 5th of the month after the billing period. */
export function defaultDueDate(period: string): string {
  const [year, month] = period.split("-").map(Number);
  if (!year || !month) {
    return toInputDate(new Date());
  }
  return toInputDate(new Date(year, month, 5));
}

export function OwnerProvider({ children }: { children: ReactNode }) {
  const { status: authStatus } = useAuth();
  const [state, setState] = useState<OwnerData>(emptyOwnerData);
  const [loadStatus, setLoadStatus] = useState<OwnerLoadStatus>("loading");
  const [loadError, setLoadError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    try {
      // Computed after mount so prerendering never sees an unstable Date.
      const period = currentPeriod();
      const today = toInputDate(new Date());
      // v1: an owner works with their first dorm; a dorm picker is backlog.
      const dorms = await fetchDorms();
      const dorm = dorms[0] ?? null;
      if (!dorm) {
        setState((prev) => ({ ...emptyOwnerData(), buildingFilter: prev.buildingFilter }));
        setLoadStatus("ready");
        return;
      }
      const [buildings, apiRooms, settings, contracts, apiBills, apiSlips, meterStatus] =
        await Promise.all([
          fetchBuildings(dorm.id),
          fetchRooms(dorm.id),
          fetchSettings(dorm.id),
          fetchContracts(dorm.id, "active"),
          fetchDormBills(dorm.id),
          fetchSlips(dorm.id),
          fetchMeterStatus(dorm.id, period),
        ]);
      const tenants = contracts.map((c) => tenantFromContract(c));
      const rooms = apiRooms.map((api) => ({
        ...roomFromApi(api, null),
        tenantId: tenants.find((t) => t.roomId === String(api.id))?.id ?? null,
      }));
      const bills = apiBills.map((b) => billFromApi(b));
      const slips = apiSlips.map((s) => slipFromApi(s));
      const meter = meterStatus.rooms;
      const metersPrev = meter.map((r) => ({
        roomId: String(r.room_id),
        water: r.water_prev,
        electric: r.electric_prev,
      }));
      const meterDrafts: Record<string, MeterDraft> = {};
      const meterRecorded: Record<string, boolean> = {};
      for (const room of meter) {
        const roomId = String(room.room_id);
        meterDrafts[roomId] = {
          roomId,
          water: room.water_current === null ? "" : String(room.water_current),
          electric: room.electric_current === null ? "" : String(room.electric_current),
        };
        meterRecorded[roomId] = room.recorded;
      }
      setState((prev) => ({
        buildingFilter: prev.buildingFilter,
        rooms,
        tenants,
        metersPrev,
        meterDrafts,
        meterRecorded,
        bills,
        slips,
        announcements: structuredClone(seedAnnouncements),
        rates: {
          waterPerUnit: satangToBaht(settings.water_per_unit),
          electricPerUnit: satangToBaht(settings.electric_per_unit),
          commonFee: satangToBaht(settings.common_fee),
        },
        dorm: { id: dorm.id, name: dorm.name, shortName: dorm.short_name },
        buildings: buildings.map((b) => ({ id: b.id, code: b.code, label: b.label })),
        dormSettings: {
          lateFeePerDay: satangToBaht(settings.late_fee_per_day),
          promptPayId: settings.promptpay_id,
          promptPayName: settings.promptpay_name,
          noticeDays: settings.notice_days,
          contractTerms: settings.contract_terms,
        },
        meterPeriod: period,
        today,
      }));
      setLoadStatus("ready");
    } catch (err) {
      setLoadError(err instanceof Error ? err.message : "โหลดข้อมูลหอพักไม่สำเร็จ");
      setLoadStatus("error");
    }
  }, []);

  // Wait for the auth session to settle before fetching: refresh tokens are
  // single-use, so firing this while AuthProvider is still restoring the
  // session would race its refresh call and could log the user out.
  useEffect(() => {
    if (authStatus === "loading" || authStatus === "anonymous") return;
    async function run() {
      await load();
    }
    void run();
  }, [authStatus, load]);

  const reload = useCallback(async () => {
    setLoadStatus("loading");
    setLoadError(null);
    await load();
  }, [load]);

  const dormId = state.dorm?.id ?? null;
  const meterPeriod = state.meterPeriod;

  const setBuildingFilter = useCallback((buildingFilter: BuildingFilter) => {
    setState((prev) => ({ ...prev, buildingFilter }));
  }, []);

  const updateMeterDraft = useCallback((roomId: string, field: "water" | "electric", value: string) => {
    setState((prev) => {
      const draft = prev.meterDrafts[roomId] ?? { roomId, water: "", electric: "" };
      const nextDraft: MeterDraft = { ...draft, [field]: value.replace(/\D/g, "") };
      const water = parseMeterValue(nextDraft.water);
      const electric = parseMeterValue(nextDraft.electric);
      const recorded = water !== null && electric !== null;
      return {
        ...prev,
        meterDrafts: { ...prev.meterDrafts, [roomId]: nextDraft },
        meterRecorded: { ...prev.meterRecorded, [roomId]: recorded },
      };
    });
  }, []);

  const saveMeters = useCallback(
    async (roomIds: string[]): Promise<number> => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      const readings = roomIds
        .map((roomId) => {
          const draft = state.meterDrafts[roomId];
          if (!draft) return null;
          const water = parseMeterValue(draft.water);
          const electric = parseMeterValue(draft.electric);
          if (water === null || electric === null) return null;
          return { room_id: Number(roomId), water, electric };
        })
        .filter((r): r is { room_id: number; water: number; electric: number } => r !== null);
      if (readings.length === 0) {
        throw new Error("ยังไม่มีค่ามิเตอร์ที่กรอกครบ");
      }
      await apiSaveMeters(dormId, { period: meterPeriod, readings });
      setState((prev) => {
        const meterRecorded = { ...prev.meterRecorded };
        for (const reading of readings) {
          meterRecorded[String(reading.room_id)] = true;
        }
        return { ...prev, meterRecorded };
      });
      return readings.length;
    },
    [dormId, meterPeriod, state.meterDrafts],
  );

  const previewBillForRoom = useCallback(
    (roomId: string): OwnerBill | null => {
      const room = getRoom(roomId, state.rooms);
      if (!room || !room.tenantId) return null;
      const prev = state.metersPrev.find((m) => m.roomId === roomId);
      const draft = state.meterDrafts[roomId];
      if (!prev || !draft) return null;
      const waterCurrent = parseMeterValue(draft.water);
      const electricCurrent = parseMeterValue(draft.electric);
      if (waterCurrent === null || electricCurrent === null) return null;
      const breakdown = computeRoomBill({
        rent: room.rent,
        waterPrev: prev.water,
        waterCurrent,
        electricPrev: prev.electric,
        electricCurrent,
        rates: state.rates,
      });
      return {
        id: `${roomId}-${meterPeriod}`,
        roomId,
        period: meterPeriod,
        periodLabel: formatPeriodLabel(meterPeriod),
        dueDate: defaultDueDate(meterPeriod),
        status: "draft",
        rent: breakdown.rent,
        water: breakdown.water,
        electric: breakdown.electric,
        common: breakdown.common,
        waterUnits: breakdown.waterUnits,
        electricUnits: breakdown.electricUnits,
      };
    },
    [meterPeriod, state.meterDrafts, state.metersPrev, state.rates, state.rooms],
  );

  const issueBills = useCallback(
    async (roomIds: string[]): Promise<IssueBillsResult> => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      const result = await apiIssueBills(dormId, {
        period: meterPeriod,
        room_ids: roomIds.map((id) => Number(id)),
      });
      const created = result.bills.map((b: ApiBill) => billFromApi(b));
      setState((prev) => {
        const byId = new Map(prev.bills.map((b) => [b.id, b]));
        for (const bill of created) {
          byId.set(bill.id, bill);
        }
        return { ...prev, bills: [...byId.values()] };
      });
      const total = created.reduce(
        (sum, b) => sum + b.rent + b.water + b.electric + b.common,
        0,
      );
      return {
        created: created.length,
        total,
        skipped: result.skipped.map((s) => ({
          roomId: String(s.room_id),
          roomCode: s.room_code,
          reason: s.reason,
        })),
      };
    },
    [dormId, meterPeriod],
  );

  const refreshBilling = useCallback(async () => {
    if (dormId === null) return;
    const [apiBills, apiSlips] = await Promise.all([
      fetchDormBills(dormId),
      fetchSlips(dormId),
    ]);
    setState((prev) => ({
      ...prev,
      bills: apiBills.map((b) => billFromApi(b)),
      slips: apiSlips.map((s) => slipFromApi(s)),
    }));
  }, [dormId]);

  const approveSlip = useCallback(
    async (slipId: string) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      await apiReviewSlip(dormId, Number(slipId), "approve");
      await refreshBilling();
    },
    [dormId, refreshBilling],
  );

  const rejectSlip = useCallback(
    async (slipId: string, reason: string) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      await apiReviewSlip(dormId, Number(slipId), "reject", reason);
      await refreshBilling();
    },
    [dormId, refreshBilling],
  );

  const addAnnouncement = useCallback((input: Omit<OwnerAnnouncement, "id" | "date">) => {
    setState((prev) => ({
      ...prev,
      announcements: [
        {
          id: `ann-${Date.now()}`,
          date: toInputDate(new Date()),
          ...input,
        },
        ...prev.announcements,
      ],
    }));
  }, []);

  const setRoomStatus = useCallback(
    async (roomId: string, status: Room["status"]) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      // "occupied" comes from contract creation; the API rejects setting it
      // manually, so keep this transition local for now.
      if (status === "occupied") {
        setState((prev) => ({
          ...prev,
          rooms: prev.rooms.map((room) => (room.id === roomId ? { ...room, status } : room)),
        }));
        return;
      }
      const api = await apiUpdateRoom(dormId, Number(roomId), { status });
      setState((prev) => ({
        ...prev,
        rooms: prev.rooms.map((room) =>
          room.id === roomId ? roomFromApi(api, room.tenantId) : room,
        ),
      }));
    },
    [dormId],
  );

  const vacantRoom = useCallback(
    async (roomId: string) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      await apiUpdateRoom(dormId, Number(roomId), { status: "vacant" });
      setState((prev) => ({
        ...prev,
        rooms: prev.rooms.map((room) =>
          room.id === roomId ? { ...room, status: "vacant" as const, tenantId: null } : room,
        ),
        tenants: prev.tenants.filter((t) => t.roomId !== roomId),
      }));
    },
    [dormId],
  );

  const createContract = useCallback(
    async (input: CreateContractInput) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      const apiInput: ApiCreateContractInput = {
        room_id: Number(input.roomId),
        name: input.name.trim(),
        phone: input.phone.trim(),
        deposit: bahtToSatang(input.deposit),
        start_date: input.startDate,
        end_date: input.endDate,
      };
      if (input.nationalId) apiInput.national_id = input.nationalId;
      if (input.emergencyName) apiInput.emergency_name = input.emergencyName;
      if (input.emergencyPhone) apiInput.emergency_phone = input.emergencyPhone;
      if (input.email) apiInput.email = input.email;
      await apiCreateContract(dormId, apiInput);
      await load();
    },
    [dormId, load],
  );

  const endContract = useCallback(
    async (contractId: string, input: { endDate?: string; note?: string }) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      await apiEndContract(dormId, Number(contractId), {
        end_date: input.endDate ?? toInputDate(new Date()),
        note: input.note,
      });
      await load();
    },
    [dormId, load],
  );

  const createRoom = useCallback(
    async (input: CreateRoomInput) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      const api = await apiCreateRoom(dormId, {
        building_id: input.buildingId,
        number: input.number,
        floor: input.floor,
        rent: bahtToSatang(input.rent),
        status: input.status,
      });
      setState((prev) => {
        const room = roomFromApi(api, null);
        return {
          ...prev,
          rooms: [...prev.rooms, room],
          meterDrafts: {
            ...prev.meterDrafts,
            [room.id]: { roomId: room.id, water: "", electric: "" },
          },
          meterRecorded: { ...prev.meterRecorded, [room.id]: false },
        };
      });
    },
    [dormId],
  );

  const updateRoom = useCallback(
    async (roomId: string, input: UpdateRoomInput) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      const api = await apiUpdateRoom(dormId, Number(roomId), {
        ...input,
        rent: input.rent === undefined ? undefined : bahtToSatang(input.rent),
      });
      setState((prev) => ({
        ...prev,
        rooms: prev.rooms.map((room) =>
          room.id === roomId ? roomFromApi(api, room.tenantId) : room,
        ),
      }));
    },
    [dormId],
  );

  const saveSettings = useCallback(
    async (input: OwnerSettingsInput) => {
      if (dormId === null) throw new Error("ยังไม่มีหอพัก");
      setSaving(true);
      try {
        let dormName = input.name;
        let dormShortName = input.shortName;
        const dorm = state.dorm;
        if (dorm && (input.name !== dorm.name || input.shortName !== dorm.shortName)) {
          const updated = await apiUpdateDorm(dormId, {
            name: input.name,
            short_name: input.shortName,
          });
          dormName = updated.name;
          dormShortName = updated.short_name;
        }
        const settings = await apiUpdateSettings(dormId, {
          water_per_unit: bahtToSatang(input.waterPerUnit),
          electric_per_unit: bahtToSatang(input.electricPerUnit),
          common_fee: bahtToSatang(input.commonFee),
          late_fee_per_day: bahtToSatang(input.lateFeePerDay),
          promptpay_id: input.promptPayId,
          promptpay_name: input.promptPayName,
          notice_days: input.noticeDays,
          contract_terms: input.contractTerms,
        });
        setState((prev) => ({
          ...prev,
          dorm: prev.dorm ? { ...prev.dorm, name: dormName, shortName: dormShortName } : prev.dorm,
          rates: {
            waterPerUnit: satangToBaht(settings.water_per_unit),
            electricPerUnit: satangToBaht(settings.electric_per_unit),
            commonFee: satangToBaht(settings.common_fee),
          },
          dormSettings: {
            lateFeePerDay: satangToBaht(settings.late_fee_per_day),
            promptPayId: settings.promptpay_id,
            promptPayName: settings.promptpay_name,
            noticeDays: settings.notice_days,
            contractTerms: settings.contract_terms,
          },
        }));
      } finally {
        setSaving(false);
      }
    },
    [dormId, state.dorm],
  );

  const filteredRooms = useMemo(() => {
    if (state.buildingFilter === "all") return state.rooms;
    return state.rooms.filter((room) => room.building === state.buildingFilter);
  }, [state.buildingFilter, state.rooms]);

  const stats = useMemo(() => {
    const roomsInScope =
      state.buildingFilter === "all"
        ? state.rooms
        : state.rooms.filter((r) => r.building === state.buildingFilter);

    const rentable = roomsInScope.filter((r) => r.status !== "maintenance").length;
    const occupied = roomsInScope.filter(
      (r) => r.tenantId && r.status !== "vacant" && r.status !== "reserved",
    ).length;
    const vacantCount = roomsInScope.filter((r) => r.status === "vacant").length;
    const occupancyRate = rentable > 0 ? Math.round((occupied / rentable) * 100) : 0;

    const currentBills = state.bills.filter((b) => b.period === meterPeriod);
    const monthRevenue = currentBills
      .filter((b) => b.status === "paid")
      .reduce((sum, b) => sum + b.rent + b.water + b.electric + b.common, 0);
    const monthExpected = currentBills
      .filter((b) => b.status !== "draft")
      .reduce((sum, b) => sum + b.rent + b.water + b.electric + b.common, 0);

    const overdueOutstanding = state.bills
      .filter((b) => b.status === "overdue" || b.status === "issued" || b.status === "pending_slip")
      .reduce((sum, b) => sum + b.rent + b.water + b.electric + b.common, 0);

    const pendingSlipCount = state.slips.filter((s) => s.status === "pending").length;

    const contractEndingSoon = state.tenants.filter((t) => {
      const days = daysBetween(state.today, t.contractEnd);
      return days >= 0 && days <= 30;
    });

    return {
      vacantCount,
      occupancyRate,
      monthRevenue,
      monthExpected,
      overdueOutstanding,
      pendingSlipCount,
      contractEndingSoon,
    };
  }, [meterPeriod, state.bills, state.buildingFilter, state.rooms, state.slips, state.tenants, state.today]);

  const value: OwnerContextValue = {
    ...state,
    ...stats,
    loadStatus,
    loadError,
    reload,
    saving,
    setBuildingFilter,
    updateMeterDraft,
    saveMeters,
    previewBillForRoom,
    issueBills,
    approveSlip,
    rejectSlip,
    addAnnouncement,
    setRoomStatus,
    vacantRoom,
    createContract,
    endContract,
    createRoom,
    updateRoom,
    saveSettings,
    filteredRooms,
  };

  return <OwnerContext.Provider value={value}>{children}</OwnerContext.Provider>;
}

export function useOwner() {
  const ctx = useContext(OwnerContext);
  if (!ctx) throw new Error("useOwner must be used within OwnerProvider");
  return ctx;
}
