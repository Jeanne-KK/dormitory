import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { apiBaseUrl, apiRequest, DEFAULT_API_BASE, withAuthRetry, type HttpResult, type TokenStore } from "./api-client.ts";

function memoryTokens(initial: string | null = "old-token"): TokenStore {
  let accessToken = initial;
  return {
    getAccessToken: () => accessToken,
    setAccessToken: (token) => {
      accessToken = token;
    },
  };
}

describe("apiBaseUrl", () => {
  it("uses NEXT_PUBLIC_API_URL and strips a trailing slash", () => {
    assert.equal(apiBaseUrl({}), DEFAULT_API_BASE);
    assert.equal(apiBaseUrl({ NEXT_PUBLIC_API_URL: "http://localhost:8080/" }), "http://localhost:8080");
  });

  it("treats an empty NEXT_PUBLIC_API_URL as same-origin", () => {
    assert.equal(apiBaseUrl({ NEXT_PUBLIC_API_URL: "" }), "");
    assert.equal(apiBaseUrl({ NEXT_PUBLIC_API_URL: "  " }), "");
  });
});

describe("withAuthRetry", () => {
  it("returns a successful response without refreshing", async () => {
    const tokens = memoryTokens("token-1");
    const calls: Array<string | null> = [];
    const result = await withAuthRetry({
      send: async (accessToken) => {
        calls.push(accessToken);
        return { status: 200, ok: true, body: { ok: true } };
      },
      refresh: async () => {
        throw new Error("refresh should not run");
      },
      tokens,
    });
    assert.equal(result.status, 200);
    assert.deepEqual(calls, ["token-1"]);
  });

  it("refreshes once after 401 and retries with the new token", async () => {
    const tokens = memoryTokens("expired");
    const calls: Array<string | null> = [];
    let refreshed = 0;
    const result = await withAuthRetry({
      send: async (accessToken) => {
        calls.push(accessToken);
        if (accessToken === "expired") {
          return { status: 401, ok: false, body: { code: "unauthorized" } };
        }
        return { status: 200, ok: true, body: { ok: true } };
      },
      refresh: async () => {
        refreshed += 1;
        return "fresh-token";
      },
      tokens,
    });
    assert.equal(result.status, 200);
    assert.equal(refreshed, 1);
    assert.deepEqual(calls, ["expired", "fresh-token"]);
    assert.equal(tokens.getAccessToken(), "fresh-token");
  });

  it("clears the session when refresh fails", async () => {
    const tokens = memoryTokens("expired");
    const first: HttpResult = { status: 401, ok: false, body: { code: "unauthorized" } };
    const result = await withAuthRetry({
      send: async () => first,
      refresh: async () => null,
      tokens,
    });
    assert.equal(result.status, 401);
    assert.equal(tokens.getAccessToken(), null);
  });

  it("clears the session when the retry is also 401", async () => {
    const tokens = memoryTokens("expired");
    const result = await withAuthRetry({
      send: async () => ({ status: 401, ok: false, body: { code: "unauthorized" } }),
      refresh: async () => "fresh-token",
      tokens,
    });
    assert.equal(result.status, 401);
    assert.equal(tokens.getAccessToken(), null);
  });

  it("does not refresh login or other skipRefresh requests", async () => {
    const tokens = memoryTokens(null);
    let refreshed = 0;
    const result = await withAuthRetry({
      send: async () => ({ status: 401, ok: false, body: { code: "invalid_credentials" } }),
      refresh: async () => {
        refreshed += 1;
        return "fresh-token";
      },
      tokens,
      skipRefresh: true,
    });
    assert.equal(result.status, 401);
    assert.equal(refreshed, 0);
    assert.equal(tokens.getAccessToken(), null);
  });

  it("clears the session and rethrows if refresh itself throws", async () => {
    const tokens = memoryTokens("expired");
    await assert.rejects(
      () =>
        withAuthRetry({
          send: async () => ({ status: 401, ok: false, body: { code: "unauthorized" } }),
          refresh: async () => {
            throw new Error("network down");
          },
          tokens,
        }),
      /network down/,
    );
    assert.equal(tokens.getAccessToken(), null);
  });
});

describe("apiRequest with FormData", () => {
  it("passes FormData through without forcing a JSON content type", async () => {
    const form = new FormData();
    form.append("file", new Blob([new Uint8Array([137, 80, 78, 71])], { type: "image/png" }), "slip.png");
    form.append("transferred_at", "2026-12-18T20:15:00");

    const calls: Array<{ url: string; init: RequestInit }> = [];
    const originalFetch = globalThis.fetch;
    globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
      calls.push({ url: String(url), init: init ?? {} });
      return { ok: true, status: 200, text: async () => "{}" } as Response;
    }) as typeof fetch;

    try {
      await apiRequest("/api/me/bills/1/slip", { method: "POST", body: form });
    } finally {
      globalThis.fetch = originalFetch;
    }

    assert.equal(calls.length, 1);
    assert.equal(calls[0]!.init.body, form);
    assert.equal((calls[0]!.init.headers as Headers).get("Content-Type"), null);
    assert.ok(calls[0]!.url.endsWith("/api/me/bills/1/slip"));
  });
});
