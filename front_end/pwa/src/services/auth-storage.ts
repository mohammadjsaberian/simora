const ACCESS_KEY = "simora.access-token";
const REFRESH_KEY = "simora.refresh-token";

export function readAccessToken() {
  return typeof window === "undefined" ? null : sessionStorage.getItem(ACCESS_KEY);
}

export function readRefreshToken() {
  return typeof window === "undefined" ? null : sessionStorage.getItem(REFRESH_KEY);
}

export function saveTokens(accessToken: string, refreshToken: string) {
  sessionStorage.setItem(ACCESS_KEY, accessToken);
  sessionStorage.setItem(REFRESH_KEY, refreshToken);
}

export function clearTokens() {
  sessionStorage.removeItem(ACCESS_KEY);
  sessionStorage.removeItem(REFRESH_KEY);
}
