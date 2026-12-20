"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import {
  AUTHZ_REFRESH_EVENT,
  changePasswordRequest,
  clearSessionToken,
  fetchMe,
  loginRequest,
  logoutRequest,
  refreshSession,
  registerRequest,
  updateMeRequest,
  type AuthUser,
} from "@/lib/api-client.ts";

type AuthStatus = "loading" | "anonymous" | "authenticated";

type AuthContextValue = {
  status: AuthStatus;
  user: AuthUser | null;
  login: (email: string, password: string) => Promise<AuthUser>;
  register: (name: string, email: string, password: string) => Promise<AuthUser>;
  logout: () => Promise<void>;
  refreshUser: () => Promise<AuthUser | null>;
  updateProfile: (input: { name?: string; phone?: string }) => Promise<AuthUser>;
  changePassword: (oldPassword: string, newPassword: string) => Promise<{ current_session_kept: boolean }>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("loading");
  const [user, setUser] = useState<AuthUser | null>(null);

  const applyUser = useCallback((next: AuthUser | null) => {
    setUser(next);
    setStatus(next ? "authenticated" : "anonymous");
  }, []);

  useEffect(() => {
    let cancelled = false;

    async function restore() {
      try {
        const session = await refreshSession();
        if (!session) {
          if (!cancelled) applyUser(null);
          return;
        }
        const me = session.user ?? (await fetchMe());
        if (!cancelled) applyUser(me);
      } catch {
        clearSessionToken();
        if (!cancelled) applyUser(null);
      }
    }

    void restore();
    return () => {
      cancelled = true;
    };
  }, [applyUser]);

  const login = useCallback(
    async (email: string, password: string) => {
      const result = await loginRequest(email, password);
      applyUser(result.user);
      return result.user;
    },
    [applyUser],
  );

  const register = useCallback(
    async (name: string, email: string, password: string) => {
      const result = await registerRequest(name, email, password);
      applyUser(result.user);
      return result.user;
    },
    [applyUser],
  );

  const logout = useCallback(async () => {
    try {
      await logoutRequest();
    } catch {
      // The in-memory token is already cleared in logoutRequest. Continue
      // signing out locally so a server error cannot trap the user.
      clearSessionToken();
    } finally {
      applyUser(null);
    }
  }, [applyUser]);

  const refreshUser = useCallback(async () => {
    const me = await fetchMe();
    applyUser(me);
    return me;
  }, [applyUser]);

  useEffect(() => {
    let disposed = false;
    async function refreshAfterForbidden() {
      try {
        const me = await fetchMe();
        if (!disposed) applyUser(me);
      } catch {
        if (!disposed) {
          clearSessionToken();
          applyUser(null);
        }
      }
    }
    const onRefresh = () => {
      void refreshAfterForbidden();
    };
    window.addEventListener(AUTHZ_REFRESH_EVENT, onRefresh);
    return () => {
      disposed = true;
      window.removeEventListener(AUTHZ_REFRESH_EVENT, onRefresh);
    };
  }, [applyUser]);

  const updateProfile = useCallback(
    async (input: { name?: string; phone?: string }) => {
      const me = await updateMeRequest(input);
      applyUser(me);
      return me;
    },
    [applyUser],
  );

  const changePassword = useCallback(async (oldPassword: string, newPassword: string) => {
    return changePasswordRequest(oldPassword, newPassword);
  }, []);

  const value = useMemo(
    () => ({
      status,
      user,
      login,
      register,
      logout,
      refreshUser,
      updateProfile,
      changePassword,
    }),
    [status, user, login, register, logout, refreshUser, updateProfile, changePassword],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return context;
}
