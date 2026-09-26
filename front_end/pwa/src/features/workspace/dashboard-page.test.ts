import {describe, expect, it} from "vitest";
import type {BusinessSnapshot, Observation} from "@/features/business/state-types";
import {buildFinancialTrend, groupComposition} from "./dashboard-data";

const observation = (domain: Observation["domain"], metric: string, period: string, amountMinor: number): Observation => ({id: Math.random(), domain, metric, period, dimension: "", amountMinor, unit: "", source: "USER_REPORTED", quality: "EXACT", observedAt: "", createdAt: "", updatedAt: ""});

describe("dashboard data derivation", () => {
  it("uses real observations and derives period profit without dummy periods", () => {
    const points = buildFinancialTrend([
      observation("REVENUE", "TOTAL_REVENUE", "2026-07", 1000),
      observation("COST", "FIXED_COST", "2026-07", 300),
      observation("COST", "DIRECT_COST", "2026-07", 200),
      observation("REVENUE", "TOTAL_REVENUE", "2026-08", 1200)
    ]);
    expect(points).toEqual([{period: "2026-07", revenue: 1000, costs: 500, profit: 500}, {period: "2026-08", revenue: 1200}]);
  });

  it("shows group composition only from category aggregates and never adds product detail", () => {
    const snapshot = {offeringGroups: [{id: 1, name: "Main"}], offerings: [{id: 9, categoryId: 1, name: "Detail", unitPrice: 9999, unitCost: 0, status: "ACTIVE"}], categoryEconomics: [{id: 1, categoryId: 1, period: "2026-08", averageSellingPriceMinor: 100, volumeMilli: 2000, volumeUnit: "UNITS", coverage: "FULL_CATEGORY", source: "USER_REPORTED", quality: "EXACT"}]} as BusinessSnapshot;
    expect(groupComposition(snapshot)).toEqual([{label: "Main", value: 200}]);
    expect(groupComposition({...snapshot, categoryEconomics: []})).toEqual([]);
  });
});
