import {describe, expect, it} from "vitest";
import type {Question} from "@/features/business/state-types";
import {multiChoiceOtherText, multiChoiceSelectionValues, nextUnansweredQuestion, normalizeQuestionValue, percentageInputValueFromApi, questionnaireCurrency, questionInputValue, updateMultiChoiceOtherText, updateMultiChoiceSelections} from "./questionnaire-utils";

const question = (id: string, answered = false): Question => ({id, type: "TEXT", labelKey: "", hintKey: "", section: "", importance: "REQUIRED", options: [], allowUnknown: false, allowApproximate: false, answer: answered ? {value: "done", quality: "EXACT", source: "USER_REPORTED", observedAt: "2026-09-01T00:00:00Z"} : undefined});

describe("adaptive questionnaire renderer", () => {
  it("resumes at the first unanswered relevant question", () => {
    expect(nextUnansweredQuestion([question("type", true), question("subtype", true), question("model")])).toBe(2);
    expect(nextUnansweredQuestion([question("type", true)])).toBe(1);
  });

  it("encodes money, quantity and rates without floating-point money", () => {
    expect(normalizeQuestionValue("MONEY", "1200", "USD")).toBe(1200);
    expect(normalizeQuestionValue("MONEY", "14000000", "IRR")).toBe(140000000);
    expect(normalizeQuestionValue("NUMBER", "12.5")).toBe(12500);
    expect(normalizeQuestionValue("PERCENTAGE", "18.25")).toBe(1825);
  });

  it.each([10, 35, 0])("round-trips %s percentage points through API basis points", (percentage) => {
    const stored = normalizeQuestionValue("PERCENTAGE", String(percentage));
    expect(percentageInputValueFromApi(stored)).toBe(percentage);
  });

  it("hydrates an existing percentage answer as percentage points", () => {
    expect(percentageInputValueFromApi(1825)).toBe(18.25);
    expect(percentageInputValueFromApi(undefined)).toBe("");
  });

  it("uses the questionnaire currency immediately after onboarding settings are saved", () => {
    const currencyQuestion = {...question("profile.currency", true), answer: {...question("profile.currency", true).answer!, value: "IRR"}};
    expect(questionnaireCurrency([currencyQuestion], "USD")).toBe("IRR");
  });

  it("restores multi-choice answers when navigating back", () => {
    const answered = {...question("channels", true), type: "MULTI_CHOICE" as const, answer: {...question("channels", true).answer!, value: ["SOCIAL", "SEARCH"]}};
    expect(questionInputValue(answered)).toEqual(["SOCIAL", "SEARCH"]);
  });

  it("preserves ordered cost drivers and supports custom Other text", () => {
    const selected = updateMultiChoiceSelections([], ["RENT", "OTHER", "LABOR"]);
    const withOther = updateMultiChoiceOtherText(selected, "seasonal permit");
    expect(withOther).toEqual(["RENT", "OTHER:seasonal permit", "LABOR"]);
    expect(multiChoiceSelectionValues(withOther)).toEqual(["RENT", "OTHER", "LABOR"]);
    expect(multiChoiceOtherText(withOther)).toBe("seasonal permit");
  });
});
