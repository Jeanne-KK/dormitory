"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { useAuth } from "@/components/auth-provider";
import { ApiError } from "@/lib/api-errors";
import { fetchMyContract, type ApiMyContract } from "@/lib/contract-api";
import { fetchMyBills, type ApiBill } from "@/lib/billing-api";

type TenantLoadStatus = "loading" | "ready" | "no-contract" | "error";

type TenantContextValue = {
  status: TenantLoadStatus;
  error: string | null;
  contract: ApiMyContract | null;
  bills: ApiBill[];
  reload: () => Promise<void>;
};

const TenantContext = createContext<TenantContextValue | null>(null);

export function TenantProvider({ children }: { children: ReactNode }) {
  const { status: authStatus } = useAuth();
  const [status, setStatus] = useState<TenantLoadStatus>("loading");
  const [error, setError] = useState<string | null>(null);
  const [contract, setContract] = useState<ApiMyContract | null>(null);
  const [bills, setBills] = useState<ApiBill[]>([]);

  const load = useCallback(async () => {
    try {
      let myContract: ApiMyContract;
      try {
        myContract = await fetchMyContract();
      } catch (err) {
        if (err instanceof ApiError && (err.status === 404 || err.code === "not_found")) {
          setContract(null);
          setBills([]);
          setStatus("no-contract");
          return;
        }
        throw err;
      }
      // Bills are scoped to the active contract; skip the call when there is
      // none because it would 404 the same way.
      const myBills = await fetchMyBills();
      setContract(myContract);
      setBills(myBills);
      setStatus("ready");
    } catch (err) {
      setError(err instanceof Error ? err.message : "โหลดข้อมูลไม่สำเร็จ");
      setStatus("error");
    }
  }, []);

  // Mirror OwnerProvider: wait for the auth session to settle so this does
  // not race the single-use refresh token during session restore.
  useEffect(() => {
    if (authStatus === "loading" || authStatus === "anonymous") return;
    async function run() {
      await load();
    }
    void run();
  }, [authStatus, load]);

  const reload = useCallback(async () => {
    await load();
  }, [load]);

  return (
    <TenantContext.Provider value={{ status, error, contract, bills, reload }}>
      {children}
    </TenantContext.Provider>
  );
}

export function useTenant() {
  const ctx = useContext(TenantContext);
  if (!ctx) throw new Error("useTenant must be used within TenantProvider");
  return ctx;
}
