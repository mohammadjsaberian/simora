"use client";

import {useEffect, useState} from "react";
import {ArrowLeft, ArrowRight, Building2, Check, Coffee, Factory, ShoppingBag, Store} from "lucide-react";
import {useTranslations} from "next-intl";
import {LoadingScreen} from "@/components/loading-screen";
import {LocaleSwitch} from "@/components/locale-switch";
import {ThemeSwitch} from "@/components/theme-switch";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {GlassForm, GlassFormField} from "@/components/ui/glass-form";
import {GlassInput} from "@/components/ui/glass-input";
import {GlassSelect} from "@/components/ui/glass-select";
import {useAuth} from "@/features/auth/auth-provider";
import {useBusinessProfile, useCompleteBusinessSetup} from "@/features/business/hooks";
import type {BusinessKind, BusinessSetupInput} from "@/features/business/types";
import {useRouter} from "@/i18n/navigation";
import {ApiError} from "@/services/api-client";
import {nextSetupStep, previousSetupStep, setupProgress, type SetupStep} from "./onboarding-flow";
import {createBusinessNameSchema, createBusinessSettingsSchema} from "./setup-schema";

const kinds: Array<{value: BusinessKind; icon: typeof Store}> = [
  {value: "RESTAURANT", icon: Store},
  {value: "CAFE", icon: Coffee},
  {value: "RETAIL", icon: ShoppingBag},
  {value: "MANUFACTURING", icon: Factory},
  {value: "OTHER", icon: Building2}
];

export function SetupWizard() {
  const t = useTranslations("Setup");
  const common = useTranslations("Common");
  const router = useRouter();
  const {authenticated, hydrated, registrationDraft, register} = useAuth();
  const profile = useBusinessProfile(authenticated);
  const complete = useCompleteBusinessSetup();
  const [step, setStep] = useState<SetupStep>("name");
  const [name, setName] = useState("");
  const [kind, setKind] = useState<BusinessKind>("RESTAURANT");
  const [country, setCountry] = useState("IR");
  const [currency, setCurrency] = useState("IRR");
  const [timezone, setTimezone] = useState("Asia/Tehran");
  const [validationError, setValidationError] = useState("");
  const [submitError, setSubmitError] = useState("");

  useEffect(() => {
    if (!hydrated || authenticated || registrationDraft) return;
    router.replace("/register");
  }, [authenticated, hydrated, registrationDraft, router]);

  useEffect(() => {
    if (!profile.data) return;
    const business = profile.data;
    queueMicrotask(() => {
      setName(business.name);
      setKind(business.kind);
      setCountry(business.country ?? "IR");
      setCurrency(business.currency || "IRR");
      setTimezone(business.timezone || "Asia/Tehran");
    });
  }, [profile.data]);

  if (!hydrated || (authenticated && profile.isPending)) return <LoadingScreen />;
  if (!authenticated && !registrationDraft) return <LoadingScreen />;

  function advance() {
    setValidationError("");
    if (step === "name") {
      const result = createBusinessNameSchema(t("nameError")).safeParse(name);
      if (!result.success) return setValidationError(result.error.issues[0]?.message ?? t("nameError"));
      setName(result.data);
    }
    if (step === "settings") {
      const result = createBusinessSettingsSchema({country: t("countryError"), currency: t("currencyError"), timezone: t("timezoneError")})
        .safeParse({country, currency, timezone});
      if (!result.success) return setValidationError(result.error.issues[0]?.message ?? common("genericError"));
    }
    setStep(nextSetupStep(step));
  }

  async function finish() {
    const input: BusinessSetupInput = {name, kind, country, currency, timezone};
    setSubmitError("");
    try {
      if (!authenticated && registrationDraft) {
        await register({
          ...registrationDraft,
          tenantName: name,
          tenantType: kind === "RESTAURANT" || kind === "CAFE" ? "food_and_beverage" : kind === "RETAIL" ? "retail" : "other"
        });
      }
      await complete.mutateAsync(input);
      router.replace("/dashboard");
    } catch (error) {
      setSubmitError(error instanceof ApiError ? error.message : common("genericError"));
    }
  }

  return (
    <main className="mx-auto min-h-dvh w-full max-w-5xl px-4 py-4 sm:px-6 sm:py-6">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2 font-bold"><span className="grid size-9 place-items-center rounded-xl bg-gradient-to-br from-[#7568f8] to-[#36c5a5] text-white">S</span>{common("appName")}</div>
        <div className="flex"><LocaleSwitch /><ThemeSwitch /></div>
      </div>

      <div className="mx-auto mt-10 max-w-2xl sm:mt-16">
        <div className="mb-7 flex items-center gap-3">
          {[1, 2, 3, 4].map((number) => (
            <div key={number} className="flex flex-1 items-center gap-3 last:flex-none">
              <span className={number <= setupProgress(step) ? "grid size-8 place-items-center rounded-full bg-[var(--primary)] text-xs font-bold text-white" : "grid size-8 place-items-center rounded-full border border-[var(--line)] bg-[var(--surface)] text-xs text-[var(--muted-foreground)]"}>{number < setupProgress(step) ? <Check className="size-4" /> : number}</span>
              {number < 4 && <span className={number < setupProgress(step) ? "h-px flex-1 bg-[var(--primary)]" : "h-px flex-1 bg-[var(--line)]"} />}
            </div>
          ))}
        </div>

        <GlassCard className="p-6 sm:p-10">
          <p className="text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]">{t("step", {current: setupProgress(step), total: 4})}</p>
          <h1 className="mt-3 text-2xl font-bold tracking-tight sm:text-3xl">{t(`${step}Title`)}</h1>
          <p className="mt-3 leading-7 text-[var(--muted-foreground)]">{t(`${step}Subtitle`)}</p>

          <div className="mt-8">
            {step === "name" && (
              <GlassForm onSubmit={(event) => { event.preventDefault(); advance(); }}>
                <GlassFormField label={t("businessName")} error={validationError || undefined}>
                  <GlassInput autoFocus value={name} onChange={(event) => setName(event.target.value)} placeholder={t("businessNamePlaceholder")} />
                </GlassFormField>
              </GlassForm>
            )}

            {step === "kind" && (
              <div className="grid gap-3 sm:grid-cols-2">
                {kinds.map(({value, icon: Icon}) => (
                  <button key={value} type="button" onClick={() => setKind(value)} className={kind === value ? "flex items-center gap-4 rounded-2xl border border-[var(--primary)] bg-[var(--primary-soft)] p-4 text-start transition" : "flex items-center gap-4 rounded-2xl border border-[var(--line)] bg-[var(--input)] p-4 text-start transition hover:border-[var(--primary)]"}>
                    <span className="grid size-10 place-items-center rounded-xl bg-[var(--surface-strong)] text-[var(--primary)]"><Icon className="size-5" /></span>
                    <span className="font-semibold">{t(`kind${value}`)}</span>
                    {kind === value && <Check className="ms-auto size-5 text-[var(--primary)]" />}
                  </button>
                ))}
              </div>
            )}

            {step === "settings" && (
              <GlassForm>
                <GlassFormField label={t("country")}>
                  <GlassSelect value={country} onChange={(event) => setCountry(event.target.value)}>
                    <option value="IR">{t("countryIR")}</option><option value="AE">{t("countryAE")}</option><option value="TR">{t("countryTR")}</option><option value="US">{t("countryUS")}</option>
                  </GlassSelect>
                </GlassFormField>
                <div className="grid gap-4 sm:grid-cols-2">
                  <GlassFormField label={t("currency")}>
                    <GlassSelect value={currency} onChange={(event) => setCurrency(event.target.value)}>
                      <option value="IRR">IRR</option><option value="AED">AED</option><option value="TRY">TRY</option><option value="USD">USD</option>
                    </GlassSelect>
                  </GlassFormField>
                  <GlassFormField label={t("timezone")} error={validationError || undefined}>
                    <GlassSelect value={timezone} onChange={(event) => setTimezone(event.target.value)}>
                      <option value="Asia/Tehran">Asia/Tehran</option><option value="Asia/Dubai">Asia/Dubai</option><option value="Europe/Istanbul">Europe/Istanbul</option><option value="UTC">UTC</option>
                    </GlassSelect>
                  </GlassFormField>
                </div>
              </GlassForm>
            )}

            {step === "complete" && (
              <div className="grid gap-3 sm:grid-cols-2">
                <Summary label={t("businessName")} value={name} />
                <Summary label={t("businessType")} value={t(`kind${kind}`)} />
                <Summary label={t("country")} value={t(`country${country}`)} />
                <Summary label={t("settingsSummary")} value={`${currency} · ${timezone}`} />
              </div>
            )}
          </div>

          {submitError && <p role="alert" className="mt-6 rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{submitError}</p>}

          <div className="mt-9 flex items-center justify-between gap-3">
            <GlassButton variant="ghost" disabled={step === "name" || complete.isPending} onClick={() => setStep(previousSetupStep(step))}><ArrowLeft className="size-4 rtl:rotate-180" />{common("back")}</GlassButton>
            {step === "complete" ? (
              <GlassButton disabled={complete.isPending} onClick={() => void finish()}>{complete.isPending ? t("completing") : t("enterWorkspace")}<ArrowRight className="size-4 rtl:rotate-180" /></GlassButton>
            ) : (
              <GlassButton onClick={advance}>{common("continue")}<ArrowRight className="size-4 rtl:rotate-180" /></GlassButton>
            )}
          </div>
        </GlassCard>
      </div>
    </main>
  );
}

function Summary({label, value}: {label: string; value: string}) {
  return <div className="rounded-2xl border border-[var(--line)] bg-[var(--input)] p-4"><p className="text-xs text-[var(--muted-foreground)]">{label}</p><p className="mt-1 font-semibold">{value}</p></div>;
}
