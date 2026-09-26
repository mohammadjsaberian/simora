import {describe, expect, it} from "vitest";
import {canonicalPeriodToJalaliMonth, currentCanonicalPeriod, currentCanonicalPeriodInTimeZone, isFuturePeriod, jalaliMonthForDate, jalaliMonthToCanonicalPeriod} from "./monthly-period";

describe("monthly check-in calendar presentation", () => {
  it("identifies and round-trips a Jalali month through the canonical API period", () => {
    expect(jalaliMonthForDate(new Date("2026-09-01T12:00:00Z"))).toEqual({year: 1405, month: 6});
    expect(jalaliMonthToCanonicalPeriod(1405, 6)).toBe("2026-08");
    expect(canonicalPeriodToJalaliMonth("2026-08")).toEqual({year: 1405, month: 6});
  });

  it("maps the Esfand to Farvardin year boundary correctly", () => {
    expect(jalaliMonthToCanonicalPeriod(1405, 12)).toBe("2027-02");
    expect(jalaliMonthToCanonicalPeriod(1406, 1)).toBe("2027-03");
    expect(canonicalPeriodToJalaliMonth("2027-02")).toEqual({year: 1405, month: 12});
    expect(canonicalPeriodToJalaliMonth("2027-03")).toEqual({year: 1406, month: 1});
  });

  it("defaults fa-IR to the current Jalali month and preserves en-US Gregorian behavior", () => {
    const now = new Date("2026-09-20T12:00:00Z");
    expect(currentCanonicalPeriod("fa-IR", now)).toBe("2026-08");
    expect(currentCanonicalPeriod("en-US", now)).toBe("2026-09");
  });

  it("accepts past/current periods and rejects next month and future years", () => {
    const now = new Date("2026-09-20T12:00:00Z");
    expect(isFuturePeriod("2026-08", "en-US", now)).toBe(false);
    expect(isFuturePeriod("2026-09", "en-US", now)).toBe(false);
    expect(isFuturePeriod("2026-10", "en-US", now)).toBe(true);
    expect(isFuturePeriod("2027-01", "en-US", now)).toBe(true);
    expect(isFuturePeriod("2026-08", "fa-IR", now)).toBe(false);
    expect(isFuturePeriod("2026-09", "fa-IR", now)).toBe(true);
  });

  it("uses the business timezone at month boundaries", () => {
    const now = new Date("2026-09-30T21:00:00Z");
    expect(currentCanonicalPeriodInTimeZone("en-US", "Asia/Tehran", now)).toBe("2026-10");
    expect(currentCanonicalPeriodInTimeZone("en-US", "America/New_York", now)).toBe("2026-09");
  });
});
