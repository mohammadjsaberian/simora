import {renderToStaticMarkup} from "react-dom/server";
import {NextIntlClientProvider} from "next-intl";
import {describe, expect, it, vi} from "vitest";
import en from "../../../messages/en-US.json";
import fa from "../../../messages/fa-IR.json";
import {formatPeriodForLocale, LocaleMonthInput} from "./locale-month-input";

vi.mock("./glass-input", async () => {
  const {createElement} = await import("react");
  return {GlassInput: (props: React.InputHTMLAttributes<HTMLInputElement>) => createElement("input", props)};
});

vi.mock("./glass-select", async () => {
  const {createElement} = await import("react");
  return {GlassSelect: (props: React.SelectHTMLAttributes<HTMLSelectElement>) => createElement("select", props)};
});

function monthName(messages: typeof fa, month: number) {
  return messages.MonthlyCheckin.month[String(month) as keyof typeof messages.MonthlyCheckin.month];
}

function renderInput(locale: "fa-IR" | "en-US", value: string) {
  const messages = locale === "fa-IR" ? fa : en;
  return renderToStaticMarkup(
    <NextIntlClientProvider locale={locale} messages={messages}>
      <LocaleMonthInput value={value} onValueChange={vi.fn()} />
    </NextIntlClientProvider>
  );
}

describe("shared locale-aware month input", () => {
  it("shows a real Jalali month for fa-IR and preserves Gregorian input for en-US", () => {
    const persian = renderInput("fa-IR", "2026-08");
    expect(persian).toContain("شهریور");
    expect(persian).toContain("۱۴۰۵");
    expect(persian).toContain("<select");

    const english = renderInput("en-US", "2026-08");
    expect(english).toContain('type="month"');
    expect(english).toContain('value="2026-08"');
    expect(english).toContain('max=');
  });

  it("formats the same canonical period by locale without changing its value", () => {
    const canonical = "2026-08";
    expect(formatPeriodForLocale(canonical, "fa-IR", (month) => monthName(fa, month))).toBe("شهریور ۱۴۰۵");
    expect(formatPeriodForLocale(canonical, "en-US", (month) => monthName(en, month))).toBe(canonical);
    expect(canonical).toBe("2026-08");
  });

  it("disables future Jalali months", () => {
    const html = renderToStaticMarkup(
      <NextIntlClientProvider locale="fa-IR" messages={fa}>
        <LocaleMonthInput value="2026-08" maxPeriod="2026-08" onValueChange={vi.fn()} />
      </NextIntlClientProvider>
    );
    expect(html).toContain('disabled=""');
  });
});
