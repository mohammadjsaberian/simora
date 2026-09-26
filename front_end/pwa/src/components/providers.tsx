"use client";

import {useState, type ReactNode} from "react";
import {QueryClient, QueryClientProvider} from "@tanstack/react-query";
import {ThemeProvider} from "next-themes";
import {AuthProvider} from "@/features/auth/auth-provider";
import {PlatformProvider} from "@/platform/platform-provider";

export function Providers({children}: {children: ReactNode}) {
  const [queryClient] = useState(() => new QueryClient({
    defaultOptions: {
      queries: {staleTime: 30_000, retry: 1, refetchOnWindowFocus: false}
    }
  }));

  return (
    <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <PlatformProvider>{children}</PlatformProvider>
        </AuthProvider>
      </QueryClientProvider>
    </ThemeProvider>
  );
}
