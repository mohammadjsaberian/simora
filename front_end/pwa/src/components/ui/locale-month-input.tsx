"use client";

import {useCallback, useMemo} from "react";
import {useLocale, useTranslations} from "next-intl";
import {canonicalPeriodToJalaliMonth, currentCanonicalPeriodInTimeZone, jalaliMonthToCanonicalPeriod} from "../../features/workspace/monthly-period";
import {GlassInput} from "./glass-input";
import {GlassSelect} from "./glass-select";

export function formatPeriodForLocale(period: string, locale: string, monthName: (month: number) => string) {
  if (locale !== "fa-IR") return period;
  const jalali = canonicalPeriodToJalaliMonth(period);
  return `${monthName(jalali.month)} ${new Intl.NumberFormat("fa-IR", {useGrouping: false}).format(jalali.year)}`;
}

export function useLocalePeriodFormatter() {
  const locale = useLocale();
  const t = useTranslations("MonthlyCheckin");
  return useCallback((period: string) => formatPeriodForLocale(period, locale, (month) => t(`month.${month}`)), [locale, t]);
}

export function LocaleMonthInput({value, onValueChange, maxPeriod, timeZone}: {value: string; onValueChange(value: string): void; maxPeriod?: string; timeZone?: string}) {
  const locale = useLocale();
  const t = useTranslations("MonthlyCheckin");
  const jalali = useMemo(() => canonicalPeriodToJalaliMonth(value), [value]);
  const maximum = maxPeriod ?? currentCanonicalPeriodInTimeZone(locale, timeZone, new Date());
  const currentJalaliYear = useMemo(() => canonicalPeriodToJalaliMonth(maximum).year, [maximum]);
  const jalaliYears = useMemo(() => {
    const years = Array.from({length: 7}, (_, index) => currentJalaliYear - index);
    if (!years.includes(jalali.year)) years.push(jalali.year);
    return years.sort((left, right) => right - left);
  }, [currentJalaliYear, jalali.year]);
  const persianYear = useMemo(() => new Intl.NumberFormat("fa-IR", {useGrouping: false}), []);

  if (locale !== "fa-IR") {
    return <GlassInput type="month" value={value} max={maximum} onChange={(event) => {if (event.target.value && event.target.value <= maximum) onValueChange(event.target.value);}} />;
  }

  return (
    <div className="grid grid-cols-2 gap-3">
      <GlassSelect value={jalali.month} onChange={(event) => onValueChange(jalaliMonthToCanonicalPeriod(jalali.year, Number(event.target.value)))}>
        {Array.from({length: 12}, (_, index) => index + 1).map((month) => <option key={month} value={month} disabled={jalaliMonthToCanonicalPeriod(jalali.year, month) > maximum}>{t(`month.${month}`)}</option>)}
      </GlassSelect>
      <GlassSelect value={jalali.year} onChange={(event) => onValueChange(jalaliMonthToCanonicalPeriod(Number(event.target.value), jalali.month))}>
        {jalaliYears.map((year) => <option key={year} value={year}>{persianYear.format(year)}</option>)}
      </GlassSelect>
    </div>
  );
}
