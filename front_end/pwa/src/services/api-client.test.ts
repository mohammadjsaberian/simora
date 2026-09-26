import {beforeEach, describe, expect, it, vi} from "vitest";

const storage = vi.hoisted(() => ({
  clearTokens: vi.fn(),
  readAccessToken: vi.fn(),
  readRefreshToken: vi.fn(),
  saveTokens: vi.fn()
}));

vi.mock("./auth-storage", () => storage);

import {apiRequest} from "./api-client";

function success<T>(data: T) {
  return new Response(JSON.stringify({data}), {status: 200, headers: {"Content-Type": "application/json"}});
}

function unauthorized() {
  return new Response(JSON.stringify({message: "authentication required", code: "UNAUTHORIZED", data: {}}), {
    status: 401,
    headers: {"Content-Type": "application/json"}
  });
}

describe("apiRequest access-token refresh", () => {
  let accessToken: string | null;
  let refreshToken: string | null;
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    accessToken = "valid-access";
    refreshToken = "valid-refresh";
    storage.readAccessToken.mockImplementation(() => accessToken);
    storage.readRefreshToken.mockImplementation(() => refreshToken);
    storage.saveTokens.mockImplementation((access: string, refresh: string) => {
      accessToken = access;
      refreshToken = refresh;
    });
    storage.clearTokens.mockImplementation(() => {
      accessToken = null;
      refreshToken = null;
    });
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    vi.clearAllMocks();
  });

  it("does not refresh when the access token is valid", async () => {
    fetchMock.mockResolvedValue(success({id: 1}));

    await expect(apiRequest<{id: number}>("/business/profile")).resolves.toEqual({id: 1});

    expect(fetchMock).toHaveBeenCalledOnce();
    expect(fetchMock.mock.calls[0][0]).toBe("/api/backend/v1/panel/business/profile");
    expect(new Headers(fetchMock.mock.calls[0][1]?.headers).get("Authorization")).toBe("Bearer valid-access");
  });

  it("refreshes once and retries the original request once with the new access token", async () => {
    fetchMock
      .mockResolvedValueOnce(unauthorized())
      .mockResolvedValueOnce(success({access_token: "new-access", refresh_token: "new-refresh"}))
      .mockResolvedValueOnce(success({id: 2}));

    await expect(apiRequest<{id: number}>("/business/profile")).resolves.toEqual({id: 2});

    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1][0]).toBe("/api/backend/v1/panel/users/refresh");
    expect(JSON.parse(String(fetchMock.mock.calls[1][1]?.body))).toEqual({refresh_token: "valid-refresh"});
    expect(storage.saveTokens).toHaveBeenCalledWith("new-access", "new-refresh");
    expect(fetchMock.mock.calls[2][0]).toBe("/api/backend/v1/panel/business/profile");
    expect(new Headers(fetchMock.mock.calls[2][1]?.headers).get("Authorization")).toBe("Bearer new-access");
  });

  it("stops after one failed refresh attempt", async () => {
    fetchMock.mockResolvedValueOnce(unauthorized()).mockResolvedValueOnce(unauthorized());

    await expect(apiRequest("/business/profile")).rejects.toMatchObject({status: 401, code: "UNAUTHORIZED"});

    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(fetchMock.mock.calls.filter(([url]) => String(url).endsWith("/users/refresh"))).toHaveLength(1);
    expect(storage.clearTokens).toHaveBeenCalledOnce();
  });

  it("shares one refresh across concurrent unauthorized responses", async () => {
    let releaseRefresh!: () => void;
    const refreshGate = new Promise<void>((resolve) => {releaseRefresh = resolve;});
    fetchMock.mockImplementation(async (url: string, init?: RequestInit) => {
      if (url.endsWith("/users/refresh")) {
        await refreshGate;
        return success({access_token: "shared-access", refresh_token: "shared-refresh"});
      }
      const authorization = new Headers(init?.headers).get("Authorization");
      return authorization === "Bearer shared-access" ? success({ok: true}) : unauthorized();
    });

    const requests = Array.from({length: 4}, () => apiRequest<{ok: boolean}>("/business/profile"));
    await vi.waitFor(() => {
      expect(fetchMock.mock.calls.filter(([url]) => String(url).endsWith("/users/refresh"))).toHaveLength(1);
    });
    releaseRefresh();

    await expect(Promise.all(requests)).resolves.toEqual(Array.from({length: 4}, () => ({ok: true})));
    expect(fetchMock.mock.calls.filter(([url]) => String(url).endsWith("/users/refresh"))).toHaveLength(1);
  });
});
