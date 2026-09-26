import {clearTokens, readAccessToken, readRefreshToken, saveTokens} from "./auth-storage";

type Envelope<T> = {data: T; message?: string; code?: string};
type TokenPair = {access_token: string; refresh_token: string};
type ApiResponse<T> = {response: Response; payload: Partial<Envelope<T>>};

const API_BASE = "/api/backend/v1/panel";
let refreshInFlight: Promise<string> | null = null;

export class ApiError extends Error {
  constructor(public readonly status: number, message: string, public readonly code = "INTERNAL") {
    super(message);
  }
}

async function send<T>(path: string, init: RequestInit, accessToken?: string | null): Promise<ApiResponse<T>> {
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");
  if (accessToken) headers.set("Authorization", `Bearer ${accessToken}`);

  let response: Response;
  try {response = await fetch(`${API_BASE}${path}`, {...init, headers});}
  catch {throw new ApiError(0, "network request failed", "NETWORK");}
  const payload = (await response.json().catch(() => ({}))) as Partial<Envelope<T>>;
  return {response, payload};
}

function responseError<T>({response, payload}: ApiResponse<T>) {
  return new ApiError(response.status, payload.message ?? "request failed", payload.code ?? "INTERNAL");
}

function signalUnauthorized() {
  clearTokens();
  if (typeof window !== "undefined") window.dispatchEvent(new Event("simora:unauthorized"));
}

async function refreshAccessToken() {
  const refreshToken = readRefreshToken();
  if (!refreshToken) throw new ApiError(401, "authentication required", "UNAUTHORIZED");

  const result = await send<TokenPair>("/users/refresh", {
    method: "POST",
    body: JSON.stringify({refresh_token: refreshToken})
  });
  if (!result.response.ok) throw responseError(result);

  const tokens = result.payload.data;
  if (!tokens?.access_token || !tokens.refresh_token) {
    throw new ApiError(401, "authentication required", "UNAUTHORIZED");
  }
  saveTokens(tokens.access_token, tokens.refresh_token);
  return tokens.access_token;
}

function sharedRefresh() {
  if (!refreshInFlight) {
    refreshInFlight = refreshAccessToken().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

export async function apiRequest<T>(path: string, init: RequestInit = {}, authenticated = true): Promise<T> {
  const accessToken = authenticated ? readAccessToken() : null;
  const first = await send<T>(path, init, accessToken);
  if (first.response.ok) return first.payload.data as T;

  if (first.response.status !== 401 || !authenticated) throw responseError(first);

  const currentAccessToken = readAccessToken();
  if (!accessToken || !currentAccessToken || accessToken === currentAccessToken) {
    try {await sharedRefresh();}
    catch (error) {
      signalUnauthorized();
      throw error;
    }
  }

  const retry = await send<T>(path, init, readAccessToken());
  if (retry.response.ok) return retry.payload.data as T;
  if (retry.response.status === 401) signalUnauthorized();
  throw responseError(retry);
}
