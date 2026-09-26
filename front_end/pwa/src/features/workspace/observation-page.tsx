"use client";

import {CalendarDays, RefreshCw} from "lucide-react";
import {useFormatter, useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {useLocalePeriodFormatter} from "@/components/ui/locale-month-input";
import {useObservations, useSnapshot} from "@/features/business/state-hooks";
import type {Observation, ObservationDomain} from "@/features/business/state-types";
import {isIrr, moneyFromApi} from "@/lib/money";
import {activityPresentation} from "./business-presentation";

export interface MetricConfig {metric: string; kind: "money" | "quantity" | "rate" | "text"; defaultUnit?: string}

export function ObservationPage({domain, metrics}: {domain: ObservationDomain; metrics: MetricConfig[]}) {
  const t = useTranslations("Data");
  const moneyT = useTranslations("MoneyInput");
  const format = useFormatter();
  const formatPeriod = useLocalePeriodFormatter();
  const snapshot = useSnapshot();
  const currency = snapshot.data?.profile.currency;
  const businessType = snapshot.data?.profile.businessType;
  const businessModel = snapshot.data?.profile.businessModel;
  const activity = activityPresentation(businessType, businessModel);
  const query = useObservations(domain);
  const allowedMetrics = new Set(metrics.map((item) => item.metric));
  const observations = query.data?.filter((item) => allowedMetrics.has(item.metric)) ?? [];

  if (domain === "CAPACITY" && !activity.capacityMeaningful) return <GlassCard className="p-8 text-center"><h1 className="text-2xl font-bold">{t("domain.CAPACITY.title")}</h1><p className="mt-3 text-[var(--muted-foreground)]">{t("capacityNotApplicable")}</p></GlassCard>;

  function display(item: Observation) {
    if (item.amountMinor != null) {
      const amount = moneyFromApi(item.amountMinor, currency);
      if (amount === null) return t("unknown");
      return isIrr(currency) ? moneyT("amount", {value: format.number(amount, {maximumFractionDigits: 1})}) : `${format.number(amount, {maximumFractionDigits: 0})} ${currency ?? ""}`;
    }
    if (item.valueMilli != null) return `${format.number(item.valueMilli / 1000)} ${t.has(`unit.${item.unit}`) ? t(`unit.${item.unit}`) : ""}`.trim();
    if (item.rateBasisPoints != null) return `${format.number(item.rateBasisPoints / 100)}%`;
    return item.textValue ?? t("unknown");
  }

  const metricName = (name: string) => name === "ACTUAL_VOLUME" ? t(activity.metricLabel)
    : name === "PRACTICAL_CAPACITY" && businessType && t.has(`capacity.${businessType}`) ? t(`capacity.${businessType}`)
      : name === "ACTIVE_CUSTOMERS" && businessType && t.has(`customer.${businessType}`) ? t(`customer.${businessType}`)
        : t(`metric.${name}`);

  return <div>
    <div className="mb-8 max-w-2xl"><p className="mb-2 text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]">{t("eyebrow")}</p><h1 className="text-3xl font-bold sm:text-4xl">{t(`domain.${domain}.title`)}</h1><p className="mt-3 leading-7 text-[var(--muted-foreground)]">{t(`domain.${domain}.subtitle`)}</p><p className="mt-4 rounded-2xl bg-[var(--primary-soft)] p-4 text-sm text-[var(--primary)]">{t("readOnlyNotice")}</p></div>
    {query.isError && <GlassCard className="p-8 text-center"><p>{t("loadError")}</p><GlassButton className="mt-4" onClick={() => void query.refetch()}><RefreshCw className="size-4" />{t("retry")}</GlassButton></GlassCard>}
    {!query.isError && observations.length === 0 && <GlassCard className="grid min-h-64 place-items-center p-8 text-center"><div><CalendarDays className="mx-auto size-8 text-[var(--primary)]" /><h2 className="mt-4 text-xl font-bold">{t("emptyTitle")}</h2><p className="mt-2 text-[var(--muted-foreground)]">{t("emptyBody")}</p></div></GlassCard>}
    {observations.length > 0 && <div className="grid gap-3">{observations.map((item) => <GlassCard key={item.id} className="flex items-center justify-between gap-4 p-5"><div><p className="font-semibold">{metricName(item.metric)}</p><p className="mt-1 text-xs text-[var(--muted-foreground)]">{formatPeriod(item.period)}{item.dimension ? ` · ${t.has(`dimension.${item.dimension}`) ? t(`dimension.${item.dimension}`) : item.dimension}` : ""}</p></div><p className="text-lg font-bold tabular-nums">{display(item)}</p></GlassCard>)}</div>}
  </div>;
}
