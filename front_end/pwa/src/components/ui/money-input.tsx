"use client";

import type {InputHTMLAttributes} from "react";
import {useFormatter, useTranslations} from "next-intl";
import {getMoneySuggestions, isIrr, normalizeMoneyText, rialToToman, tomanToRial} from "@/lib/money";
import {GlassInput} from "./glass-input";

type MoneyInputProps = Omit<InputHTMLAttributes<HTMLInputElement>, "type" | "value" | "onChange" | "inputMode"> & {
  currency?: string;
  value: string | number;
  onValueChange(value: string): void;
};

export function MoneyInput({currency, value, onValueChange, ...props}: MoneyInputProps) {
  const t = useTranslations("MoneyInput");
  const format = useFormatter();
  const iranian = isIrr(currency);
  const suggestions = getMoneySuggestions(value, currency);
  const rial = iranian ? tomanToRial(value) : null;
  const toman = rial === null ? null : rialToToman(rial);

  if (!iranian) {
    return <GlassInput {...props} type="number" inputMode="numeric" value={value} onChange={(event) => onValueChange(event.target.value)} />;
  }

  function suggestionLabel(suggestion: number) {
    const [divisor, key] = suggestion >= 1_000_000_000_000
      ? [1_000_000_000_000, "trillion"] as const
      : suggestion >= 1_000_000_000
        ? [1_000_000_000, "billion"] as const
        : suggestion >= 1_000_000
          ? [1_000_000, "million"] as const
          : [1_000, "thousand"] as const;
    return t(key, {value: format.number(suggestion / divisor, {maximumFractionDigits: 3})});
  }

  return (
    <div>
      <GlassInput
        {...props}
        type="text"
        inputMode="decimal"
        value={value}
        onChange={(event) => onValueChange(event.target.value)}
      />
      {toman !== null && normalizeMoneyText(value) !== "" && (
        <p className="mt-2 text-xs tabular-nums text-[var(--muted-foreground)]">{t("amount", {value: format.number(toman, {maximumFractionDigits: 1})})}</p>
      )}
      {suggestions.length > 0 && (
        <div className="mt-2 flex flex-wrap gap-2">
          {suggestions.map((suggestion) => (
            <button
              key={suggestion}
              type="button"
              className="rounded-full border border-[var(--line)] bg-[var(--surface)] px-3 py-2 text-xs font-semibold text-[var(--muted-foreground)] transition hover:border-[var(--primary)] hover:text-[var(--primary)]"
              onClick={() => onValueChange(String(suggestion))}
            >
              {suggestionLabel(suggestion)}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
