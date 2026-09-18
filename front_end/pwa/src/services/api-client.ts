import {clearTokens, readAccessToken} from "./auth-storage";

type Envelope<T> = {data: T; message?: string};

export class ApiError extends Error {
  constructor(public readonly status: number, message: string) {
    super(message);
  }
}

export async function apiRequest<T>(path: string, init: RequestInit = {}, authenticated = true): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");
  if (authenticated) {
    const token = readAccessToken();
    if (token) headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`/api/backend/v1/panel${path}`, {...init, headers});
  const payload = (await response.json().catch(() => ({}))) as Partial<Envelope<T>>;
  if (!response.ok) {
    if (response.status === 401 && authenticated) {
      clearTokens();
      window.dispatchEvent(new Event("simora:unauthorized"));
    }
    throw new ApiError(response.status, payload.message ?? "request failed");
  }
  return payload.data as T;
}
