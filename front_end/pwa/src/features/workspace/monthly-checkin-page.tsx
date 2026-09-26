"use client";
import {useState} from "react";
import {ArrowLeft, CalendarDays} from "lucide-react";
import {useLocale, useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {GlassFormField} from "@/components/ui/glass-form";
import {LocaleMonthInput, useLocalePeriodFormatter} from "@/components/ui/locale-month-input";
import {QuestionnaireFlow} from "@/features/onboarding/questionnaire-flow";
import {useSnapshot} from "@/features/business/state-hooks";
import {currentCanonicalPeriod, currentCanonicalPeriodInTimeZone} from "./monthly-period";

export function MonthlyCheckinPage() {
  const locale = useLocale();
  const t = useTranslations("MonthlyCheckin");
  const snapshot = useSnapshot();
  const [period, setPeriod] = useState(() => currentCanonicalPeriod(locale, new Date()));
  const [open, setOpen] = useState(false);
  const maximum = currentCanonicalPeriodInTimeZone(locale, snapshot.data?.profile.timezone, new Date());
  const formatPeriod = useLocalePeriodFormatter();
  const periodLabel = formatPeriod(period);
  const history = snapshot.data?.monthlyHistory ?? (snapshot.data?.monthly ? [snapshot.data.monthly] : []);

  if (open) return (
    <div>
      <div className="mx-auto mb-6 flex w-full max-w-3xl flex-col gap-4">
        <GlassButton variant="ghost" className="self-start" onClick={() => setOpen(false)}><ArrowLeft className="size-4 rtl:rotate-180" />{t("backToHistory")}</GlassButton>
        <GlassFormField label={t("periodLabel")} hint={locale === "fa-IR" ? t("jalaliHint") : undefined}>
          <LocaleMonthInput value={period} onValueChange={setPeriod} maxPeriod={maximum} timeZone={snapshot.data?.profile.timezone} />
        </GlassFormField>
      </div>
      <QuestionnaireFlow key={period} mode="MONTHLY_CHECKIN" period={period} periodLabel={periodLabel} />
    </div>
  );

  return (
    <div>
      <div className="flex flex-col items-start justify-between gap-5 sm:flex-row sm:items-end">
        <div className="max-w-2xl"><p className="text-xs font-semibold uppercase tracking-[.16em] text-[var(--primary)]">{t("eyebrow")}</p><h1 className="mt-2 text-3xl font-bold">{t("title")}</h1><p className="mt-3 leading-7 text-[var(--muted-foreground)]">{t("subtitle")}</p></div>
        <GlassButton onClick={() => {setPeriod(maximum); setOpen(true);}}><CalendarDays className="size-4" />{t("updateCurrent")}</GlassButton>
      </div>
      <GlassCard className="mt-8 p-5">
        <GlassFormField label={t("openPeriod")} hint={locale === "fa-IR" ? t("jalaliHint") : undefined}>
          <div className="flex flex-col gap-3 sm:flex-row"><div className="flex-1"><LocaleMonthInput value={period} onValueChange={setPeriod} maxPeriod={maximum} timeZone={snapshot.data?.profile.timezone} /></div><GlassButton variant="secondary" onClick={() => setOpen(true)}>{t("open")}</GlassButton></div>
        </GlassFormField>
      </GlassCard>
      <section className="mt-8"><h2 className="text-xl font-bold">{t("historyTitle")}</h2><div className="mt-4 grid gap-3 sm:grid-cols-2">{history.map((item) => <button key={item.period} type="button" onClick={() => {setPeriod(item.period); setOpen(true);}} className="rounded-2xl border border-[var(--line)] bg-[var(--surface)] p-4 text-start transition hover:border-[var(--primary)]"><span className="font-semibold">{formatPeriod(item.period)}</span><span className="ms-3 rounded-full bg-[var(--primary-soft)] px-2.5 py-1 text-xs font-bold text-[var(--primary)]">{t(`status.${item.status}`)}</span></button>)}{history.length === 0 && <GlassCard className="p-8 text-center text-[var(--muted-foreground)]">{t("historyEmpty")}</GlassCard>}</div></section>
    </div>
  );
}
