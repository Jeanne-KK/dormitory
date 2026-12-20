import { ApiError, formatApiError, type ErrorResponseBody } from "./api-errors.ts";

export const DEFAULT_API_BASE = "http://localhost:8080";
export const AUTHZ_REFRESH_EVENT = "authz:refresh";

export type AuthUser = {
  id: number;
  name: string;
  email: string;
  /** Transitional server mirror; never used for authorization in the client. */
  role?: string;
  roles: { key: string; name: string }[];
  permissions: string[];
  phone?: string | null;
  is_active: boolean;
  last_login_at?: string | null;
  created_at: string;
};

export type AuthResponse = {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: AuthUser;
};

export type HttpResult = {
  status: number;
  ok: boolean;
  body: unknown;
};

export type TokenStore = {
  getAccessToken: () => string | null;
  setAccessToken: (token: string | null) => void;
};

// Access token stays in memory only — never localStorage.
const memoryToken: TokenStore = (() => {
  let accessToken: string | null = null;
  return {
    getAccessToken: () => accessToken,
    setAccessToken: (token: string | null) => {
      accessToken = token;
    },
  };
})();

export const tokenStore: TokenStore = memoryToken;

export function apiBaseUrl(env?: { NEXT_PUBLIC_API_URL?: string }): string {
  // An explicit empty value means same-origin (relative /api/...), so a
  // production build behind nginx does not bake in a LAN IP.
  const raw = (env ?? { NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL }).NEXT_PUBLIC_API_URL;
  if (raw === undefined) {
    return DEFAULT_API_BASE;
  }
  return raw.trim().replace(/\/$/, "");
}

export async function withAuthRetry(params: {
  send: (accessToken: string | null) => Promise<HttpResult>;
  refresh: () => Promise<string | null>;
  tokens: TokenStore;
  skipRefresh?: boolean;
}): Promise<HttpResult> {
  const first = await params.send(params.tokens.getAccessToken());
  if (first.status !== 401 || params.skipRefresh) {
    return first;
  }

  let nextToken: string | null;
  try {
    nextToken = await params.refresh();
  } catch (err) {
    params.tokens.setAccessToken(null);
    throw err;
  }

  if (!nextToken) {
    params.tokens.setAccessToken(null);
    return first;
  }

  params.tokens.setAccessToken(nextToken);
  const retry = await params.send(nextToken);
  if (retry.status === 401) {
    params.tokens.setAccessToken(null);
  }
  return retry;
}

type RequestOptions = {
  method?: string;
  body?: unknown;
  skipRefresh?: boolean;
  accessToken?: string | null;
};

async function sendRequest(path: string, options: RequestOptions, accessToken: string | null): Promise<HttpResult> {
  const headers = new Headers();
  // FormData must keep its browser-managed multipart boundary header.
  const isFormData = typeof FormData !== "undefined" && options.body instanceof FormData;
  if (options.body !== undefined && !isFormData) {
    headers.set("Content-Type", "application/json");
  }
  const token = accessToken ?? null;
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`${apiBaseUrl()}${path}`, {
    method: options.method ?? "GET",
    headers,
    credentials: "include",
    body:
      options.body === undefined
        ? undefined
        : isFormData
          ? (options.body as FormData)
          : JSON.stringify(options.body),
  });

  const text = await response.text();
  let body: unknown = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch {
      body = text;
    }
  }

  return { status: response.status, ok: response.ok, body };
}

function throwApiError(body: unknown, status: number): never {
  const payload = isErrorBody(body) ? body : undefined;
  if (status === 403 && typeof window !== "undefined") {
    // Permissions can change between requests without reissuing the JWT. Ask
    // AuthProvider to reload /api/me so menus and guards stop showing stale UI.
    window.dispatchEvent(new Event(AUTHZ_REFRESH_EVENT));
  }
  throw new ApiError(formatApiError(payload, status), {
    code: payload?.code,
    status,
    details: payload?.details,
  });
}

function throwIfError(result: HttpResult): void {
  if (result.ok) {
    return;
  }
  throwApiError(result.body, result.status);
}

function isErrorBody(body: unknown): body is ErrorResponseBody {
  return typeof body === "object" && body !== null;
}

async function refreshAccessToken(): Promise<string | null> {
  const result = await sendRequest("/api/auth/refresh", { method: "POST", skipRefresh: true }, null);
  if (!result.ok) {
    return null;
  }
  const body = result.body as AuthResponse;
  if (!body?.access_token) {
    return null;
  }
  return body.access_token;
}

export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const skipRefresh = options.skipRefresh ?? isAuthSessionPath(path, options.method);
  const result = await withAuthRetry({
    send: (accessToken) => sendRequest(path, options, accessToken),
    refresh: refreshAccessToken,
    tokens: tokenStore,
    skipRefresh,
  });
  throwIfError(result);
  return result.body as T;
}

/**
 * Downloads a binary file with the same token/refresh retry behavior as
 * apiRequest. The Response rides in HttpResult.body so the retry machinery
 * can inspect the status; the body is consumed only after the final attempt.
 */
export async function apiFileRequest(path: string): Promise<Blob> {
  const result = await withAuthRetry({
    send: async (accessToken) => {
      const headers = new Headers();
      if (accessToken) {
        headers.set("Authorization", `Bearer ${accessToken}`);
      }
      const response = await fetch(`${apiBaseUrl()}${path}`, {
        method: "GET",
        headers,
        credentials: "include",
      });
      return { status: response.status, ok: response.ok, body: response } as HttpResult;
    },
    refresh: refreshAccessToken,
    tokens: tokenStore,
  });
  const response = result.body as Response;
  if (result.ok) {
    return response.blob();
  }
  let body: unknown = null;
  try {
    const text = await response.text();
    if (text) {
      try {
        body = JSON.parse(text);
      } catch {
        body = text;
      }
    }
  } catch {
    body = null;
  }
  throwApiError(body, result.status);
}

function isAuthSessionPath(path: string, method?: string): boolean {
  const verb = (method ?? "GET").toUpperCase();
  return (
    (verb === "POST" && path === "/api/auth/login") ||
    (verb === "POST" && path === "/api/auth/register") ||
    (verb === "POST" && path === "/api/auth/refresh") ||
    (verb === "POST" && path === "/api/auth/logout")
  );
}

export function clearSessionToken(): void {
  tokenStore.setAccessToken(null);
}

export function setSessionToken(token: string | null): void {
  tokenStore.setAccessToken(token);
}

export async function loginRequest(email: string, password: string): Promise<AuthResponse> {
  const result = await apiRequest<AuthResponse>("/api/auth/login", {
    method: "POST",
    body: { email, password },
    skipRefresh: true,
  });
  setSessionToken(result.access_token);
  return result;
}

export async function registerRequest(name: string, email: string, password: string): Promise<AuthResponse> {
  const result = await apiRequest<AuthResponse>("/api/auth/register", {
    method: "POST",
    body: { name, email, password },
    skipRefresh: true,
  });
  setSessionToken(result.access_token);
  return result;
}

export async function refreshSession(): Promise<AuthResponse | null> {
  const result = await sendRequest("/api/auth/refresh", { method: "POST" }, null);
  if (!result.ok) {
    clearSessionToken();
    return null;
  }
  const body = result.body as AuthResponse;
  if (!body?.access_token) {
    clearSessionToken();
    return null;
  }
  setSessionToken(body.access_token);
  return body;
}

export async function fetchMe(): Promise<AuthUser> {
  return apiRequest<AuthUser>("/api/me");
}

export async function updateMeRequest(input: { name?: string; phone?: string }): Promise<AuthUser> {
  return apiRequest<AuthUser>("/api/me", { method: "PATCH", body: input });
}

export async function changePasswordRequest(
  oldPassword: string,
  newPassword: string,
): Promise<{ message: string; current_session_kept: boolean }> {
  return apiRequest("/api/me/password", {
    method: "POST",
    body: { old_password: oldPassword, new_password: newPassword },
  });
}

export async function logoutRequest(): Promise<void> {
  try {
    await apiRequest("/api/auth/logout", { method: "POST", skipRefresh: true });
  } finally {
    // Always drop the in-memory token so the user can leave even if the
    // server call fails. The error is rethrown by the caller if needed.
    clearSessionToken();
  }
}
