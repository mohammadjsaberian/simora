import type {AppPlatform} from "./types";

type TelegramWebApp = {
  ready?: () => void;
  expand?: () => void;
  HapticFeedback?: {impactOccurred?: (kind: "light" | "medium") => void};
};

declare global {
  interface Window {
    Telegram?: {WebApp?: TelegramWebApp};
  }
}

export function getTelegramPlatform(): AppPlatform | null {
  const webApp = typeof window === "undefined" ? undefined : window.Telegram?.WebApp;
  if (!webApp) return null;

  return {
    kind: "telegram",
    ready: () => webApp.ready?.(),
    expand: () => webApp.expand?.(),
    haptic: (kind = "light") => webApp.HapticFeedback?.impactOccurred?.(kind)
  };
}
