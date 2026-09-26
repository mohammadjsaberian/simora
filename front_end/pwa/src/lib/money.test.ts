import {describe, expect, it} from "vitest";
import {getMoneySuggestions, getTomanSuggestions, moneyFromApi, moneyToApi, rialToToman, tomanToRial} from "./money";

describe("Iranian money conversion", () => {
  it("starts Toman suggestions at one thousand and grows by powers of ten", () => {
    expect(getTomanSuggestions("300")).toEqual([
      300_000,
      3_000_000,
      30_000_000,
      300_000_000,
      3_000_000_000,
      30_000_000_000,
      300_000_000_000
    ]);
    expect(getMoneySuggestions("300", "IRR")).toEqual(getTomanSuggestions("300"));
  });

  it("converts a selected Toman suggestion exactly once for the API", () => {
    expect(getTomanSuggestions("5")[3]).toBe(5_000_000);
    expect(moneyToApi(5_000_000, "IRR")).toBe(50_000_000);
  });

  it("converts an IRR API value to Toman for display", () => {
    expect(rialToToman(140_000_000)).toBe(14_000_000);
    expect(moneyFromApi(140_000_000, "IRR")).toBe(14_000_000);
  });

  it("round-trips a saved Toman amount through the existing API representation", () => {
    const saved = moneyToApi(300_000, "IRR");
    expect(saved).toBe(3_000_000);
    expect(moneyFromApi(saved!, "IRR")).toBe(300_000);
  });

  it("leaves non-IRR money unchanged and provides no Toman suggestions", () => {
    expect(moneyToApi(14_000_000, "USD")).toBe(14_000_000);
    expect(moneyFromApi(14_000_000, "USD")).toBe(14_000_000);
    expect(getMoneySuggestions("14", "USD")).toEqual([]);
  });

  it("returns no suggestions for empty or invalid input", () => {
    expect(getTomanSuggestions("")).toEqual([]);
    expect(getTomanSuggestions("not-money")).toEqual([]);
    expect(tomanToRial("not-money")).toBeNull();
  });

  it("rejects overflow without losing precision", () => {
    const largestSafeToman = Math.floor(Number.MAX_SAFE_INTEGER / 10);
    expect(tomanToRial(largestSafeToman)).toBe(largestSafeToman * 10);
    expect(tomanToRial(String(largestSafeToman + 1))).toBeNull();
    expect(moneyToApi(String(Number.MAX_SAFE_INTEGER), "USD")).toBe(Number.MAX_SAFE_INTEGER);
    expect(moneyToApi("9007199254740992", "USD")).toBeNull();
  });
});
