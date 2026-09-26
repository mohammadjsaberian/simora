import {describe, expect, it} from "vitest";
import type {Question} from "@/features/business/state-types";
import {resolveQuestionPresentation} from "./question-presentation";

function question(id: string, options: string[] = []): Question {
  return {id, type: options.length ? "SINGLE_CHOICE" : "NUMBER", labelKey: `question.${id}`, hintKey: `hint.${id}`, section: "OPERATIONS", importance: "RECOMMENDED", options: options.map((value) => ({value, labelKey: `unit.${value}`})), allowUnknown: true, allowApproximate: true};
}

describe("business-type question presentation", () => {
  it.each(["RETAIL", "SERVICES", "MANUFACTURING", "HEALTHCARE", "EDUCATION", "FOOD_AND_BEVERAGE"])("adapts capacity wording for %s without changing the canonical question", (businessType) => {
    const canonical = question("operations.capacity");
    const result = resolveQuestionPresentation(canonical, businessType);
    expect(result.labelKey).toBe(`${businessType}.capacity.label`);
    expect(result.hintKey).toBe(`${businessType}.capacity.hint`);
    expect(canonical.id).toBe("operations.capacity");
  });

  it("uses the generic fallback for OTHER and unknown business types", () => {
    const canonical = question("operations.capacity");
    expect(resolveQuestionPresentation(canonical, "OTHER")).toEqual({options: canonical.options});
    expect(resolveQuestionPresentation(canonical, "UNKNOWN")).toEqual({options: canonical.options});
  });

  it.each(["offerings.volume", "offerings.direct_cost", "customers.active", "monthly.volume", "monthly.capacity"])("adapts %s without mutating its canonical identity or answer", (id) => {
    const canonical = {...question(id), answer: {value: 42, quality: "EXACT" as const, source: "USER_REPORTED", observedAt: "2026-09-18T00:00:00Z"}};
    const before = structuredClone(canonical);
    const result = resolveQuestionPresentation(canonical, "RETAIL");
    expect(result.labelKey).toBeTruthy();
    expect(result.hintKey).toBeTruthy();
    expect(canonical).toEqual(before);
    expect(canonical.id).toBe(id);
    expect(canonical.answer?.value).toBe(42);
  });

  it("changes with business type but not subtype", () => {
    const canonical = question("monthly.volume");
    const retailFashion = resolveQuestionPresentation(canonical, {businessType: "RETAIL", businessSubtype: "FASHION"}.businessType);
    const retailGrocery = resolveQuestionPresentation(canonical, {businessType: "RETAIL", businessSubtype: "GROCERY"}.businessType);
    expect(retailFashion).toEqual(retailGrocery);
    expect(resolveQuestionPresentation(canonical, "SERVICES").labelKey).not.toBe(retailFashion.labelKey);
  });

  it("shows only relevant existing unit options for a known business type", () => {
    const canonical = question("offerings.volume_unit", ["HOURS", "TRANSACTIONS", "CUSTOMERS", "PROJECTS"]);
    const services = resolveQuestionPresentation(canonical, "SERVICES");
    expect(services.options.map(({value}) => value)).toEqual(["CUSTOMERS", "HOURS", "PROJECTS"]);
    expect(canonical.options.map(({value}) => value)).toEqual(["HOURS", "TRANSACTIONS", "CUSTOMERS", "PROJECTS"]);
  });

  it("prioritizes representative type-specific units", () => {
    const healthcare = question("offerings.volume_unit", ["SESSIONS", "APPOINTMENTS", "TREATMENTS", "PATIENT_VISITS"]);
    expect(resolveQuestionPresentation(healthcare, "HEALTHCARE").options.map(({value}) => value)).toEqual(["PATIENT_VISITS", "APPOINTMENTS", "TREATMENTS"]);
    const manufacturing = question("offerings.volume_unit", ["ORDERS", "BATCHES", "UNITS_PRODUCED"]);
    expect(resolveQuestionPresentation(manufacturing, "MANUFACTURING").options.map(({value}) => value)).toEqual(["UNITS_PRODUCED", "BATCHES"]);
  });

  it("does not change the existing monthly check-in unit ordering", () => {
    const healthcare = question("monthly.volume_unit", ["SESSIONS", "APPOINTMENTS", "TREATMENTS", "PATIENT_VISITS"]);
    expect(resolveQuestionPresentation(healthcare, "HEALTHCARE").options.map(({value}) => value)).toEqual(["PATIENT_VISITS", "TREATMENTS", "APPOINTMENTS", "SESSIONS"]);
  });

  it("uses distinct healthcare presentation keys for monthly activity and unique patients", () => {
    expect(resolveQuestionPresentation(question("monthly.volume"), "HEALTHCARE").labelKey).toBe("HEALTHCARE.monthlyVolume.label");
    expect(resolveQuestionPresentation(question("monthly.customers"), "HEALTHCARE").labelKey).toBe("HEALTHCARE.monthlyCustomers.label");
    expect(resolveQuestionPresentation(question("monthly.customers"), "RETAIL").labelKey).toBeUndefined();
  });

  it("presents the two meaningful granularity choices with their existing values", () => {
    const canonical = {
      ...question("offerings.granularity", ["CATEGORY", "DETAILED", "MIXED", "IMPORT_READY"]),
      options: ["CATEGORY", "DETAILED", "MIXED", "IMPORT_READY"].map((value) => ({value, labelKey: `granularity.${value}`}))
    };
    const result = resolveQuestionPresentation(canonical, "RETAIL");
    expect(result.options).toEqual([
      {value: "CATEGORY", labelKey: "granularity.CATEGORY", descriptionKey: "granularityDescription.CATEGORY"},
      {value: "DETAILED", labelKey: "granularity.DETAILED", descriptionKey: "granularityDescription.DETAILED"}
    ]);
  });

  it("adds contextual cost examples by business type only", () => {
    expect(resolveQuestionPresentation(question("cost.raw_material_monthly"), "FOOD_AND_BEVERAGE").exampleKey).toBe("contextExample.rawMaterial.FOOD_AND_BEVERAGE");
    expect(resolveQuestionPresentation(question("cost.raw_material_monthly"), "MANUFACTURING").exampleKey).toBeUndefined();
    expect(resolveQuestionPresentation(question("cost.inventory_purchase_monthly"), "RETAIL").exampleKey).toBe("contextExample.inventoryPurchase.RETAIL");
  });
});
