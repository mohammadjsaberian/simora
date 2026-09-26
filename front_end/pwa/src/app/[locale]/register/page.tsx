"use client";

import {useMemo, useState} from "react";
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
import {createRegisterSchema} from "@/features/auth/register-schema";
import {Link, useRouter} from "@/i18n/navigation";
import {ApiError} from "@/services/api-client";
import {postRegistrationRoute} from "@/features/workspace/routing";

export default function RegisterPage() {
  const t = useTranslations("Register");
  const common = useTranslations("Common");
  const {register: registerAccount} = useAuth();
  const router = useRouter();
  const schema = useMemo(() => createRegisterSchema({
    invalidEmail: t("invalidEmail"), businessNameInvalid: t("businessNameInvalid"), passwordInvalid: t("passwordInvalid"), passwordMismatch: t("passwordMismatch")
  }), [t]);
  type FormData = z.infer<typeof schema>;
  const {register, handleSubmit, formState: {errors, isSubmitting}} = useForm<FormData>({resolver: zodResolver(schema)});
  const [submitError, setSubmitError] = useState("");

  const onSubmit = handleSubmit(async (values) => {
    setSubmitError("");
    try {
      await registerAccount({email: values.email, password: values.password, tenantName: values.businessName, tenantType: "other"});
      router.replace(postRegistrationRoute);
    } catch (cause) {
      const code = cause instanceof ApiError ? cause.code : "INTERNAL";
      setSubmitError(t(code === "CONFLICT" ? "errorConflict" : code === "NETWORK" ? "errorNetwork" : code === "SERVICE_UNAVAILABLE" ? "errorUnavailable" : "submitError"));
    }
  });

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-6xl flex-col px-4 py-4 sm:px-6">
      <div className="flex justify-end gap-1"><LocaleSwitch /><ThemeSwitch /></div>
      <div className="grid flex-1 place-items-center py-8">
        <GlassCard className="soft-enter w-full max-w-md p-6 sm:p-9">
          <span className="mb-6 grid size-12 place-items-center rounded-2xl bg-gradient-to-br from-[#7568f8] to-[#36c5a5] text-white shadow-xl shadow-violet-500/20"><Sparkles className="size-5" /></span>
          <p className="mb-2 text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]">{t("eyebrow")}</p>
          <h1 className="text-3xl font-bold tracking-tight">{t("title")}</h1>
          <p className="mt-3 leading-7 text-[var(--muted-foreground)]">{t("subtitle")}</p>

          <GlassForm className="mt-8" onSubmit={onSubmit} noValidate>
            <GlassFormField label={t("businessName")} error={errors.businessName?.message}>
              <GlassInput autoComplete="organization" placeholder={t("businessNamePlaceholder")} {...register("businessName")} />
            </GlassFormField>
            <GlassFormField label={t("email")} error={errors.email?.message}>
              <GlassInput type="email" autoComplete="email" placeholder={t("emailPlaceholder")} {...register("email")} />
            </GlassFormField>
            <GlassFormField label={t("password")} error={errors.password?.message} hint={t("passwordHint")}>
              <GlassInput type="password" autoComplete="new-password" {...register("password")} />
            </GlassFormField>
            <GlassFormField label={t("confirmPassword")} error={errors.confirmPassword?.message}>
              <GlassInput type="password" autoComplete="new-password" {...register("confirmPassword")} />
            </GlassFormField>
            {submitError && <p role="alert" className="rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{submitError}</p>}
            <GlassButton className="w-full" type="submit" disabled={isSubmitting}>{isSubmitting ? t("submitting") : t("continue")}<ArrowRight className="size-4 rtl:rotate-180" /></GlassButton>
          </GlassForm>
          <p className="mt-7 text-center text-sm text-[var(--muted-foreground)]">
            {t("hasAccount")} <Link href="/login" className="font-semibold text-[var(--primary)]">{t("signIn")}</Link>
          </p>
          <p className="mt-4 text-center text-xs text-[var(--muted-foreground)]">{common("appName")}</p>
        </GlassCard>
      </div>
    </main>
  );
}
