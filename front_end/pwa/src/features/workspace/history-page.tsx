"use client";

import {useFormatter, useTranslations} from "next-intl";
import {GlassCard} from "@/components/ui/glass-card";
import {useLocalePeriodFormatter} from "@/components/ui/locale-month-input";
import {useObservations} from "@/features/business/state-hooks";

export function HistoryPage() {
  const t = useTranslations("History"); const dataT = useTranslations("Data"); const f = useFormatter(); const formatPeriod = useLocalePeriodFormatter(); const query = useObservations();
  const metric = (name: string) => dataT.has(`metric.${name}`) ? dataT(`metric.${name}`) : t("recordedInformation");
  return <div><p className="text-xs font-semibold uppercase tracking-[.16em] text-[var(--primary)]">{t("eyebrow")}</p><h1 className="mt-2 text-3xl font-bold">{t("title")}</h1><p className="mt-3 text-[var(--muted-foreground)]">{t("subtitle")}</p><div className="mt-8 grid gap-3">{query.data?.map((item) => <GlassCard key={item.id} className="grid gap-2 p-5 sm:grid-cols-[9rem_1fr_auto]"><span className="text-sm text-[var(--muted-foreground)]">{formatPeriod(item.period)}</span><span className="font-semibold">{t(`domain.${item.domain}`)} · {metric(item.metric)}</span><span className="text-xs text-[var(--muted-foreground)]">{f.dateTime(new Date(item.observedAt), {dateStyle: "medium"})}</span></GlassCard>)}{query.data?.length === 0 && <GlassCard className="p-8 text-center text-[var(--muted-foreground)]">{t("empty")}</GlassCard>}</div></div>;
}
