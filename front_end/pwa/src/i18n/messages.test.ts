import {describe, expect, it} from "vitest";
import en from "../../messages/en-US.json";
import fa from "../../messages/fa-IR.json";
import {PRESENTED_BUSINESS_TYPES} from "../features/onboarding/question-presentation";

describe("critical localized business flows", () => {
  it("provides both locales for registration, adaptive onboarding, and monthly check-in", () => {
    for (const messages of [en, fa]) {
      expect(messages.Register.businessName).toBeTruthy();
      expect(messages.Questionnaire.question.profile.subtype).toBeTruthy();
      expect(messages.Questionnaire.question.monthly.revenue).toBeTruthy();
      expect(messages.Dashboard.monthly.COMPLETE).toBeTruthy();
    }
  });

  it("provides equivalent business-type question presentations in both locales", () => {
    const presentations = [en.QuestionPresentation, fa.QuestionPresentation] as Array<Record<string, Record<string, {label: string; hint: string}>>>;
    for (const messages of presentations) {
      for (const businessType of PRESENTED_BUSINESS_TYPES) {
        const expected = ["offeringVolume", "directCost", "capacity", "activeCustomers", "monthlyVolume", ...(businessType === "HEALTHCARE" ? ["monthlyCustomers"] : []), "capacityChange"];
        expect(Object.keys(messages[businessType])).toEqual(expected);
        for (const presentation of Object.values(messages[businessType])) {
          expect(presentation.label).toBeTruthy();
          expect(presentation.hint).toBeTruthy();
        }
      }
    }
  });

  it("keeps focused questionnaire option copy synchronized across locales", () => {
    expect(Object.keys(fa.Questionnaire.activityUnit)).toEqual(Object.keys(en.Questionnaire.activityUnit));
    expect(Object.keys(fa.Questionnaire.granularityDescription)).toEqual(Object.keys(en.Questionnaire.granularityDescription));
    for (const unit of Object.keys(en.Questionnaire.activityUnit) as Array<keyof typeof en.Questionnaire.activityUnit>) {
      expect(Object.keys(fa.Questionnaire.activityUnit[unit])).toEqual(Object.keys(en.Questionnaire.activityUnit[unit]));
    }
  });

  it("provides subtype-native behavior terms for all 60 canonical type/subtype pairs", () => {
    const english = en.BehaviorPresentation.terms;
    const persian = fa.BehaviorPresentation.terms;
    expect(Object.keys(persian)).toEqual(Object.keys(english));
    const pairs = Object.entries(english).flatMap(([businessType, subtypes]) => Object.keys(subtypes).map((subtype) => `${businessType}/${subtype}`));
    expect(pairs).toHaveLength(60);
    for (const [businessType, subtypes] of Object.entries(english)) {
      expect(Object.keys(persian[businessType as keyof typeof persian])).toEqual(Object.keys(subtypes));
      for (const terms of Object.values(subtypes)) expect(Object.keys(terms)).toEqual(["costContext", "costChange", "priceTarget", "capacityDemand", "capacityResources", "criticalResources"]);
    }
    expect(english.RETAIL.FASHION).not.toEqual(english.RETAIL.GOLD_JEWELRY);
  });

  it("provides synchronized percentage guidance and all Jalali month names", () => {
    expect(Object.keys(fa.MonthlyCheckin.month)).toEqual(Object.keys(en.MonthlyCheckin.month));
    expect(Object.values(fa.MonthlyCheckin.month)).toEqual(["فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور", "مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"]);
    for (const messages of [en, fa]) {
      expect(messages.Questionnaire.hint.economic.general_inflation).toBeTruthy();
      expect(messages.Questionnaire.hint.economic.business_cost_inflation).toBeTruthy();
      expect(messages.Questionnaire.hint.economic.selling_price_change).toBeTruthy();
      expect(messages.Questionnaire.hint.monthly.cost_change_rate).toBeTruthy();
      expect(messages.Questionnaire.hint.monthly.selling_price_change).toBeTruthy();
      expect(messages.Questionnaire.hint.monthly.capacity_change).toBeTruthy();
    }
  });
});
