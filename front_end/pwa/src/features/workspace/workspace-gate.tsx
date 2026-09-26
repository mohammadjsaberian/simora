"use client";

import {useEffect, type ReactNode} from "react";
import {useTranslations} from "next-intl";
import {LoadingScreen} from "@/components/loading-screen";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {useBusinessProfile} from "@/features/business/hooks";
import {useRouter} from "@/i18n/navigation";
import {ApiError} from "@/services/api-client";

export function WorkspaceGate({children}: {children: ReactNode}) {
  const profile = useBusinessProfile();
  const router = useRouter();
  const t = useTranslations("Workspace");
  const needsSetup = (profile.error instanceof ApiError && profile.error.status === 404) || (profile.data && !profile.data.setupCompleted);

  useEffect(() => {
    if (needsSetup) router.replace("/setup");
  }, [needsSetup, router]);

  if (profile.isPending || needsSetup) return <LoadingScreen />;
  if (profile.isError) {
    return <div className="grid min-h-dvh place-items-center p-4"><GlassCard className="max-w-md p-8 text-center"><h1 className="text-xl font-bold">{t("loadErrorTitle")}</h1><p className="mt-3 text-[var(--muted-foreground)]">{t("loadErrorBody")}</p><GlassButton className="mt-6" onClick={() => void profile.refetch()}>{t("retry")}</GlassButton></GlassCard></div>;
  }
  return <>{children}</>;
}
