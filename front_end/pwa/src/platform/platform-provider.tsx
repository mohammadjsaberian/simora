"use client";

import {createContext, useContext, useEffect, useMemo, type ReactNode} from "react";
import {browserPlatform} from "./browser";
import {getTelegramPlatform} from "./telegram";
import type {AppPlatform} from "./types";

const PlatformContext = createContext<AppPlatform>(browserPlatform);

export function PlatformProvider({children}: {children: ReactNode}) {
  const platform = useMemo(() => getTelegramPlatform() ?? browserPlatform, []);
  useEffect(() => {
    platform.ready();
    platform.expand();
  }, [platform]);
  return <PlatformContext.Provider value={platform}>{children}</PlatformContext.Provider>;
}

export function usePlatform() {
  return useContext(PlatformContext);
}
