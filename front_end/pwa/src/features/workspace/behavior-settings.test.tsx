import {renderToStaticMarkup} from "react-dom/server";
import {NextIntlClientProvider} from "next-intl";
import {describe, expect, it, vi} from "vitest";
import en from "../../../messages/en-US.json";
import fa from "../../../messages/fa-IR.json";
import type {BehaviorProfile} from "@/features/business/state-types";
import {BehaviorSummary, initialBehaviorSettingsView, transitionBehaviorSettings} from "./behavior-settings";

vi.mock("@/i18n/navigation", () => ({useRouter: () => ({replace: vi.fn()})}));

const savedProfile: BehaviorProfile = {
  costDrivers: ["CLINICAL_STAFF", "MEDICAL_SUPPLIES"],
  costImpactLag: "WEEKS",
  repricingLag: "UNDER_ONE_MONTH",
  capacityFlexibility: "MEDIUM",
  criticalResourceDependency: "HIGH"
};

function renderSummary(locale: "fa-IR" | "en-US", profile = savedProfile) {
  return renderToStaticMarkup(<NextIntlClientProvider locale={locale} messages={locale === "fa-IR" ? fa : en}>
    <BehaviorSummary profile={profile} businessType="HEALTHCARE" businessSubtype="CLINIC" />
  </NextIntlClientProvider>);
}

describe("business behavior view/edit UX", () => {
  it("starts in read-only summary and opens the existing editor only after Edit", () => {
    expect(initialBehaviorSettingsView).toEqual({mode: "SUMMARY", index: 0, saved: false});
    expect(transitionBehaviorSettings(initialBehaviorSettingsView, {type: "EDIT"})).toEqual({mode: "EDIT", index: 0, saved: false});
  });

  it("preserves Back/Next and returns to the summary after the final saved answer", () => {
    let view = transitionBehaviorSettings(initialBehaviorSettingsView, {type: "EDIT"});
    view = transitionBehaviorSettings(view, {type: "ANSWER_SAVED", questionCount: 5});
    expect(view).toEqual({mode: "EDIT", index: 1, saved: false});
    view = transitionBehaviorSettings(view, {type: "BACK"});
    expect(view.index).toBe(0);
    view = {...view, index: 4};
    expect(transitionBehaviorSettings(view, {type: "ANSWER_SAVED", questionCount: 5})).toEqual({mode: "SUMMARY", index: 0, saved: true});
  });

  it.each([
    {locale: "fa-IR" as const, expected: ["نیروی درمانی", "مواد مصرفی پزشکی", "طی چند هفته", "کمتر از یک ماه", "متوسط", "زیاد"]},
    {locale: "en-US" as const, expected: ["Clinical staff", "Medical supplies", "Within a few weeks", "Under one month", "Medium", "High"]}
  ])("renders saved values and subtype-aware labels in $locale", ({locale, expected}) => {
    const html = renderSummary(locale);
    expect(html).toContain('data-testid="behavior-summary"');
    for (const value of expected) expect(html).toContain(value);
    expect(html).not.toContain("BehaviorPresentation.");
    expect(html).not.toContain("<input");
  });

  it("renders updated saved values in the summary", () => {
    const html = renderSummary("en-US", {...savedProfile, capacityFlexibility: "HIGH", criticalResourceDependency: "VERY_HIGH"});
    expect(html).toContain("Very high");
    expect(html).toContain("High");
  });
});
