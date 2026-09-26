"use client";

import {useTranslations} from "next-intl";
import {GlassCard} from "@/components/ui/glass-card";
import {useSnapshot} from "@/features/business/state-hooks";
import {BehaviorSettings} from "./behavior-settings";

export function BusinessOverviewPage({settings = false}: {settings?: boolean}) {
  const t = useTranslations("Overview"); const q = useTranslations("Questionnaire"); const snapshot = useSnapshot(); const p = snapshot.data?.profile;
  const localized = (key: string, fallback?: string) => q.has(key) ? q(key) : fallback;
  const fields = p ? [
    {key: "name", value: p.name},
    {key: "type", value: localized(`business.type.${p.businessType}`, p.businessType)},
    {key: "subtype", value: p.businessSubtype ? localized(`business.subtype.${p.businessType}.${p.businessSubtype}`, p.businessSubtype) : undefined},
    {key: "model", value: localized(`business.model.${p.businessModel}`, p.businessModel)},
    {key: "stage", value: p.stage ? localized(`stage.${p.stage}`, p.stage) : undefined},
    {key: "teamSize", value: p.approximateSize ? localized(`size.${p.approximateSize}`, p.approximateSize) : undefined},
    {key: "country", value: p.country ? localized(p.country === "ZZ" ? "country.OTHER" : `country.${p.country}`, p.country) : undefined},
    {key: "currency", value: localized(`currency.${p.currency}`, p.currency)},
    {key: "timezone", value: localized(`timezone.${p.timezone}`, p.timezone)}
  ] : [];
  return <div><p className="text-xs font-semibold uppercase tracking-[.16em] text-[var(--primary)]">{t("eyebrow")}</p><h1 className="mt-2 text-3xl font-bold">{t(settings ? "settingsTitle" : "title")}</h1><p className="mt-3 text-[var(--muted-foreground)]">{t(settings ? "settingsSubtitle" : "subtitle")}</p><div className="mt-8 grid gap-4 sm:grid-cols-2">{fields.map((field) => field.value && <GlassCard key={field.key} className="p-5"><p className="text-xs text-[var(--muted-foreground)]">{t(`field.${field.key}`)}</p><p className="mt-2 font-bold">{field.value}</p></GlassCard>)}</div>{settings && <BehaviorSettings />}</div>;
}
