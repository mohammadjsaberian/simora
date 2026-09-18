"use client";

import {useEffect} from "react";
import {useTranslations} from "next-intl";
import {LoadingScreen} from "@/components/loading-screen";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {useAuth} from "@/features/auth/auth-provider";
import {useBusinessProfile} from "@/features/business/hooks";
import {useRouter} from "@/i18n/navigation";
import {ApiError} from "@/services/api-client";
import {resolveWorkspaceRoute, type WorkspaceProfileState} from "./routing";

function profileState(profile: ReturnType<typeof useBusinessProfile>): WorkspaceProfileState {
  if (profile.isPending) return "loading";
  if (profile.error instanceof ApiError && profile.error.status === 404) return "missing";
  if (profile.isError) return "error";
  return profile.data?.setupCompleted ? "complete" : "incomplete";
}

export function WorkspaceEntry() {
  const {authenticated, hydrated} = useAuth();
  const profile = useBusinessProfile(hydrated && authenticated);
  const router = useRouter();
  const t = useTranslations("Workspace");
  const state = !hydrated ? "loading" : profileState(profile);

  useEffect(() => {
    if (!hydrated) return;
    const destination = resolveWorkspaceRoute(authenticated, state);
    if (destination) router.replace(destination);
  }, [authenticated, hydrated, router, state]);

  if (state !== "error") return <LoadingScreen />;
  return (
    <main className="grid min-h-dvh place-items-center p-4">
      <GlassCard className="max-w-md p-8 text-center">
        <h1 className="text-xl font-bold">{t("loadErrorTitle")}</h1>
        <p className="mt-3 text-[var(--muted-foreground)]">{t("loadErrorBody")}</p>
        <GlassButton className="mt-6" onClick={() => void profile.refetch()}>{t("retry")}</GlassButton>
      </GlassCard>
    </main>
  );
}
