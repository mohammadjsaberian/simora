const persianDate = new Intl.DateTimeFormat("en-US-u-ca-persian-nu-latn", {
  timeZone: "UTC",
  year: "numeric",
  month: "numeric",
  day: "numeric"
});

export interface JalaliMonth {
  year: number;
  month: number;
}

function jalaliDateParts(date: Date) {
  const parts = Object.fromEntries(
    persianDate.formatToParts(date)
      .filter((part) => part.type === "year" || part.type === "month" || part.type === "day")
      .map((part) => [part.type, Number(part.value)])
  );
  return {year: parts.year, month: parts.month, day: parts.day};
}

function canonicalPeriod(date: Date) {
  return `${date.getUTCFullYear()}-${String(date.getUTCMonth() + 1).padStart(2, "0")}`;
}

export function jalaliMonthForDate(date: Date): JalaliMonth {
  const {year, month} = jalaliDateParts(date);
  return {year, month};
}

// The API stores a Gregorian YYYY-MM key. Anchor each Jalali month to the
// Gregorian month containing its actual first day so this is not a relabeling.
export function jalaliMonthToCanonicalPeriod(year: number, month: number) {
  if (!Number.isInteger(year) || !Number.isInteger(month) || month < 1 || month > 12) throw new Error("Invalid Jalali month");
  const start = Date.UTC(year + 621, 0, 1, 12);
  const end = Date.UTC(year + 622, 11, 31, 12);
  for (let time = start; time <= end; time += 86_400_000) {
    const date = new Date(time);
    const parts = jalaliDateParts(date);
    if (parts.year === year && parts.month === month && parts.day === 1) return canonicalPeriod(date);
  }
  throw new Error("Jalali month is outside the supported calendar range");
}

export function canonicalPeriodToJalaliMonth(period: string): JalaliMonth {
  const match = /^(\d{4})-(0[1-9]|1[0-2])$/.exec(period);
  if (!match) throw new Error("Invalid canonical period");
  const year = Number(match[1]);
  const month = Number(match[2]);
  for (let day = 1; day <= 31; day++) {
    const date = new Date(Date.UTC(year, month - 1, day, 12));
    if (date.getUTCMonth() !== month - 1) break;
    const jalali = jalaliDateParts(date);
    if (jalali.day === 1) return {year: jalali.year, month: jalali.month};
  }
  throw new Error("Canonical period does not contain a Jalali month boundary");
}

export function currentCanonicalPeriod(locale: string, now: Date) {
  if (locale === "fa-IR") {
    const current = jalaliMonthForDate(now);
    return jalaliMonthToCanonicalPeriod(current.year, current.month);
  }
  return canonicalPeriod(now);
}

export function currentCanonicalPeriodInTimeZone(locale: string, timeZone: string | undefined, now: Date) {
  if (!timeZone) return currentCanonicalPeriod(locale, now);
  try {
    const parts = Object.fromEntries(new Intl.DateTimeFormat("en-US", {timeZone, year: "numeric", month: "numeric", day: "numeric"}).formatToParts(now).filter((part) => ["year", "month", "day"].includes(part.type)).map((part) => [part.type, Number(part.value)]));
    return currentCanonicalPeriod(locale, new Date(Date.UTC(parts.year, parts.month - 1, parts.day, 12)));
  } catch {
    return currentCanonicalPeriod(locale, now);
  }
}

export function isFuturePeriod(period: string, locale: string, now: Date) {
  return period > currentCanonicalPeriod(locale, now);
}
