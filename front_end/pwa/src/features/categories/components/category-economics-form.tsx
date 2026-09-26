"use client";

import {useEffect, useState} from "react";
import {useLocale, useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassForm, GlassFormField} from "@/components/ui/glass-form";
import {GlassInput} from "@/components/ui/glass-input";
import {LocaleMonthInput} from "@/components/ui/locale-month-input";
import {MoneyInput} from "@/components/ui/money-input";
import {GlassModal} from "@/components/ui/glass-modal";
import {GlassSelect} from "@/components/ui/glass-select";
import {useBusinessProfile} from "@/features/business/hooks";
import {useCategoryEconomics, useSnapshot, useUpsertCategoryEconomics} from "@/features/business/state-hooks";
import {moneyInputValueFromApi, moneyToApi} from "@/lib/money";
import {ApiError} from "@/services/api-client";
import {activityPresentation} from "@/features/workspace/business-presentation";
import {currentCanonicalPeriod, currentCanonicalPeriodInTimeZone} from "@/features/workspace/monthly-period";
import type {Category} from "../types/category";

export function CategoryEconomicsForm({category, onOpenChange}: {category?: Category; onOpenChange(open: boolean): void}) {
  const t = useTranslations("Categories"); const dataT = useTranslations("Data"); const common = useTranslations("Common"); const moneyT = useTranslations("MoneyInput"); const locale = useLocale(); const profile = useBusinessProfile(); const snapshot = useSnapshot(); const list = useCategoryEconomics(); const save = useUpsertCategoryEconomics();
  const currency = snapshot.data?.profile.currency ?? profile.data?.currency; const activity = activityPresentation(snapshot.data?.profile.businessType, snapshot.data?.profile.businessModel);
  const currentPeriod = currentCanonicalPeriodInTimeZone(locale, snapshot.data?.profile.timezone, new Date());
  const unitOptions = activity.configurableUnits ? [...new Set([activity.unit, ...activity.configurableUnits])] : [];
  const [period, setPeriod] = useState(() => currentCanonicalPeriod(locale, new Date())); const [price, setPrice] = useState(""); const [cost, setCost] = useState(""); const [volume, setVolume] = useState(""); const [unit, setUnit] = useState(activity.unit); const [coverage, setCoverage] = useState<"FULL_CATEGORY" | "DETAIL_ONLY">("FULL_CATEGORY"); const [error, setError] = useState("");
  useEffect(() => {const current = list.data?.find((item) => item.categoryId === category?.id && item.period === period); queueMicrotask(() => {setPrice(moneyInputValueFromApi(current?.averageSellingPriceMinor, currency)); setCost(moneyInputValueFromApi(current?.averageDirectCostMinor, currency)); setVolume(current?.volumeMilli != null ? String(current.volumeMilli / 1000) : ""); setUnit(current?.volumeUnit || activity.unit); setCoverage(current?.coverage ?? "FULL_CATEGORY");});}, [activity.unit, category?.id, currency, list.data, period]);
  async function submit(event: React.FormEvent) {event.preventDefault(); if (!category) return; setError(""); if (period > currentPeriod) {setError(t("futurePeriod")); return;} const averageSellingPriceMinor = price === "" ? undefined : moneyToApi(price, currency); const averageDirectCostMinor = cost === "" ? undefined : moneyToApi(cost, currency); if (averageSellingPriceMinor === null || averageDirectCostMinor === null) {setError(moneyT("invalid")); return;} try {await save.mutateAsync({categoryId: category.id, period, averageSellingPriceMinor, averageDirectCostMinor, volumeMilli: volume === "" ? undefined : Math.round(Number(volume) * 1000), volumeUnit: unit, coverage, source: "USER_REPORTED", quality: "EXACT"}); onOpenChange(false);} catch (cause) {setError(cause instanceof ApiError ? cause.message : common("genericError"));}}
  return <GlassModal open={Boolean(category)} onOpenChange={onOpenChange} closeLabel={common("close")} title={t("economicsTitle", {name: category?.name ?? ""})} description={t("economicsBody")}><GlassForm className="mt-7" onSubmit={submit}><GlassFormField label={t("period")}><LocaleMonthInput value={period} onValueChange={setPeriod} maxPeriod={currentPeriod} timeZone={snapshot.data?.profile.timezone} /></GlassFormField><div className="grid gap-3 sm:grid-cols-2"><GlassFormField label={t("averagePrice")}><MoneyInput currency={currency} min="0" step="1" value={price} onValueChange={setPrice} /></GlassFormField><GlassFormField label={t("averageCost")} hint={t("averageCostHint")}><MoneyInput currency={currency} min="0" step="1" value={cost} onValueChange={setCost} /></GlassFormField></div><div className="grid gap-3 sm:grid-cols-2"><GlassFormField label={dataT(activity.metricLabel)}><GlassInput type="number" min="0" step="0.001" value={volume} onChange={(event) => setVolume(event.target.value)} /></GlassFormField>{unitOptions.length > 0 && <GlassFormField label={t("volumeUnit")}><GlassSelect value={unit} onChange={(event) => setUnit(event.target.value)}>{unitOptions.map((item) => <option key={item} value={item}>{dataT(`unit.${item}`)}</option>)}</GlassSelect></GlassFormField>}</div>{error && <p role="alert" className="rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{error}</p>}<GlassButton type="submit" disabled={save.isPending}>{save.isPending ? common("saving") : common("save")}</GlassButton></GlassForm></GlassModal>;
}
