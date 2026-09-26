import {renderToStaticMarkup} from "react-dom/server";
import {NextIntlClientProvider} from "next-intl";
import {describe, expect, it} from "vitest";
import {MoneyInput} from "./money-input";

const messages = {
  MoneyInput: {
    amount: "{value} تومان",
    thousand: "{value} هزار تومان",
    million: "{value} میلیون تومان",
    billion: "{value} میلیارد تومان",
    trillion: "{value} تریلیون تومان",
    invalid: "یک مبلغ معتبر وارد کنید."
  }
};

function renderSharedMoneyInput() {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="fa-IR" messages={messages}>
      <MoneyInput currency="IRR" value="300" onValueChange={() => undefined} />
    </NextIntlClientProvider>
  );
}

describe("shared onboarding and workspace MoneyInput", () => {
  it("renders thousand-first Toman suggestions for onboarding money fields", () => {
    const html = renderSharedMoneyInput();
    expect(html).toContain("۳۰۰ هزار تومان");
    expect(html).toContain("۳ میلیون تومان");
  });

  it("renders the full shared suggestion range for workspace money fields", () => {
    const html = renderSharedMoneyInput();
    expect(html).toContain("۳۰ میلیارد تومان");
    expect(html).toContain("۳۰۰ میلیارد تومان");
    expect(html).not.toContain("IRR");
  });
});
