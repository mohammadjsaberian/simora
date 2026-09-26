"use client";

import {useEffect} from "react";
import {LocaleSwitch} from "@/components/locale-switch";
import {ThemeSwitch} from "@/components/theme-switch";
import {LoadingScreen} from "@/components/loading-screen";
import {useAuth} from "@/features/auth/auth-provider";
import {useRouter} from "@/i18n/navigation";
import {QuestionnaireFlow} from "./questionnaire-flow";

export function SetupWizard() {
  const {authenticated, hydrated} = useAuth();
  const router = useRouter();
  useEffect(() => {if (hydrated && !authenticated) router.replace("/register");}, [authenticated, hydrated, router]);
  if (!hydrated || !authenticated) return <LoadingScreen />;
  return <main className="mx-auto min-h-dvh w-full max-w-5xl px-4 py-4 sm:px-6 sm:py-6"><div className="mb-8 flex justify-end gap-1"><LocaleSwitch /><ThemeSwitch /></div><QuestionnaireFlow mode="ONBOARDING" /></main>;
}
