"use client";

import {useEffect, useMemo, useState} from "react";
import {zodResolver} from "@hookform/resolvers/zod";
import {ArrowRight, Sparkles} from "lucide-react";
import {useTranslations} from "next-intl";
import {useForm} from "react-hook-form";
import {z} from "zod";
import {LocaleSwitch} from "@/components/locale-switch";
import {ThemeSwitch} from "@/components/theme-switch";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {GlassForm, GlassFormField} from "@/components/ui/glass-form";
import {GlassInput} from "@/components/ui/glass-input";
import {useAuth} from "@/features/auth/auth-provider";
import {createLoginSchema} from "@/features/auth/schema";
import {Link, useRouter} from "@/i18n/navigation";
import {ApiError} from "@/services/api-client";

export default function LoginPage() {
  const t = useTranslations("Auth");
  const common = useTranslations("Common");
  const {authenticated, hydrated, login} = useAuth();
  const router = useRouter();
  const [submitError, setSubmitError] = useState("");
  const schema = useMemo(() => createLoginSchema({invalidEmail: t("invalidEmail"), passwordRequired: t("passwordRequired")}), [t]);
  type FormData = z.infer<typeof schema>;
  const {register, handleSubmit, formState: {errors, isSubmitting}} = useForm<FormData>({resolver: zodResolver(schema)});

  useEffect(() => {
    if (hydrated && authenticated) router.replace("/entry");
  }, [authenticated, hydrated, router]);

  const onSubmit = handleSubmit(async (values) => {
    setSubmitError("");
    try {
      await login(values);
      router.replace("/entry");
    } catch (cause) {
      const code = cause instanceof ApiError ? cause.code : "INTERNAL";
      setSubmitError(t(code === "NETWORK" ? "networkError" : code === "SERVICE_UNAVAILABLE" ? "serviceUnavailable" : "invalidCredentials"));
    }
  });

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-6xl flex-col px-4 py-4 sm:px-6">
      <div className="flex justify-end gap-1">
        <LocaleSwitch />
        <ThemeSwitch />
      </div>
      <div className="grid flex-1 place-items-center py-8">
        <GlassCard className="soft-enter w-full max-w-md p-6 sm:p-9">
          <div className="mb-8">
            <span className="mb-6 grid size-12 place-items-center rounded-2xl bg-gradient-to-br from-[#7568f8] to-[#36c5a5] text-white shadow-xl shadow-violet-500/20">
              <Sparkles className="size-5" />
            </span>
            <p className="mb-2 text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]">{t("eyebrow")}</p>
            <h1 className="text-3xl font-bold tracking-tight">{t("title")}</h1>
            <p className="mt-3 leading-7 text-[var(--muted-foreground)]">{t("subtitle")}</p>
          </div>

          <GlassForm onSubmit={onSubmit} noValidate>
            <GlassFormField label={t("email")} error={errors.email?.message}>
              <GlassInput id="email" type="email" autoComplete="email" placeholder={t("emailPlaceholder")} aria-invalid={Boolean(errors.email)} {...register("email")} />
            </GlassFormField>
            <GlassFormField label={t("password")} error={errors.password?.message}>
              <GlassInput id="password" type="password" autoComplete="current-password" placeholder={t("passwordPlaceholder")} aria-invalid={Boolean(errors.password)} {...register("password")} />
            </GlassFormField>
            {submitError && <p role="alert" className="rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{submitError}</p>}
            <GlassButton className="mt-2 w-full" type="submit" disabled={isSubmitting}>
              {isSubmitting ? t("submitting") : t("submit")}
              {!isSubmitting && <ArrowRight className="size-4 rtl:rotate-180" />}
            </GlassButton>
          </GlassForm>
          <p className="mt-7 text-center text-sm text-[var(--muted-foreground)]">
            {t("noAccount")} <Link href="/register" className="font-semibold text-[var(--primary)]">{t("createAccount")}</Link>
          </p>
          <p className="mt-7 text-center text-xs text-[var(--muted-foreground)]">{common("appName")}</p>
        </GlassCard>
      </div>
    </main>
  );
}
