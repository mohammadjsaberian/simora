export interface AppPlatform {
  kind: "telegram" | "browser";
  ready(): void;
  expand(): void;
  haptic(kind?: "light" | "medium"): void;
}
