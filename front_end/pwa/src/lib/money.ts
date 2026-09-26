const RIALS_PER_TOMAN = BigInt(10);
const MAX_SAFE_INTEGER = BigInt(Number.MAX_SAFE_INTEGER);
const SUGGESTION_MULTIPLIERS = [
  BigInt(1_000),
  BigInt(10_000),
  BigInt(100_000),
  BigInt(1_000_000),
  BigInt(10_000_000),
  BigInt(100_000_000),
  BigInt(1_000_000_000)
] as const;
const MAX_SUGGESTED_TOMAN = BigInt(1_000_000_000_000);

export function isIrr(currency?: string) {
  return currency?.toUpperCase() === "IRR";
}

export function normalizeMoneyText(value: string | number) {
  return String(value)
    .trim()
    .replace(/[۰-۹]/g, (digit) => String("۰۱۲۳۴۵۶۷۸۹".indexOf(digit)))
    .replace(/[٠-٩]/g, (digit) => String("٠١٢٣٤٥٦٧٨٩".indexOf(digit)))
    .replace(/[٬,\s]/g, "")
    .replace(/٫/g, ".");
}

function tomanAsRial(value: string | number) {
  const normalized = normalizeMoneyText(value);
  const match = /^(\d+)(?:\.(\d))?$/.exec(normalized);
  if (!match) return null;
  const rial = BigInt(match[1]) * RIALS_PER_TOMAN + BigInt(match[2] ?? "0");
  return rial <= MAX_SAFE_INTEGER ? rial : null;
}

export function tomanToRial(value: string | number) {
  const rial = tomanAsRial(value);
  return rial === null ? null : Number(rial);
}

export function rialToToman(value: number) {
  if (!Number.isSafeInteger(value)) return null;
  return value / Number(RIALS_PER_TOMAN);
}

export function moneyFromApi(value: number, currency?: string) {
  if (!Number.isSafeInteger(value)) return null;
  return isIrr(currency) ? rialToToman(value) : value;
}

export function moneyInputValueFromApi(value: unknown, currency?: string) {
  if (typeof value !== "number") return value == null ? "" : String(value);
  const converted = moneyFromApi(value, currency);
  return converted === null ? "" : String(converted);
}

export function moneyToApi(value: string | number, currency?: string) {
  if (isIrr(currency)) return tomanToRial(value);
  const normalized = normalizeMoneyText(value);
  const parsed = Number(normalized);
  if (!Number.isFinite(parsed) || parsed < 0) return null;
  const rounded = Math.round(parsed);
  return Number.isSafeInteger(rounded) ? rounded : null;
}

export function getTomanSuggestions(value: string | number) {
  const normalized = normalizeMoneyText(value);
  if (!/^\d+$/.test(normalized)) return [];
  const seed = BigInt(normalized);
  if (seed <= BigInt(0)) return [];

  return [...new Set(SUGGESTION_MULTIPLIERS
    .map((multiplier) => seed * multiplier)
    .filter((candidate) => candidate <= MAX_SUGGESTED_TOMAN && candidate * RIALS_PER_TOMAN <= MAX_SAFE_INTEGER)
    .map(Number))];
}

export function getMoneySuggestions(value: string | number, currency?: string) {
  return isIrr(currency) ? getTomanSuggestions(value) : [];
}
