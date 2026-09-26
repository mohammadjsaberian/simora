import type {AppPlatform} from "./types";

export const browserPlatform: AppPlatform = {
  kind: "browser",
  ready() {},
  expand() {},
  haptic() {}
};
