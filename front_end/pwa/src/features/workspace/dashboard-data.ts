import type {BusinessSnapshot, Observation} from "../business/state-types";

export interface FinancialPoint {period: string; revenue?: number; costs?: number; profit?: number}

export function buildFinancialTrend(observations: Observation[]): FinancialPoint[] {
  const periods = new Map<string, FinancialPoint>();
  for (const item of observations) {
    if (item.amountMinor == null || (item.domain !== "REVENUE" && item.domain !== "COST")) continue;
    const point = periods.get(item.period) ?? {period: item.period};
    if (item.domain === "REVENUE" && item.metric === "TOTAL_REVENUE") point.revenue = item.amountMinor;
    if (item.domain === "COST") point.costs = (point.costs ?? 0) + item.amountMinor;
    periods.set(item.period, point);
  }
  return [...periods.values()].sort((a, b) => a.period.localeCompare(b.period)).slice(-6).map((point) => ({...point, profit: point.revenue != null && point.costs != null ? point.revenue - point.costs : undefined}));
}

export function groupComposition(snapshot: BusinessSnapshot) {
  const latestPeriod = [...snapshot.categoryEconomics].sort((a, b) => b.period.localeCompare(a.period))[0]?.period;
  if (!latestPeriod) return [];
  return snapshot.categoryEconomics.filter((item) => item.period === latestPeriod).map((item) => {
    const group = snapshot.offeringGroups.find((candidate) => candidate.id === item.categoryId);
    const amount = item.revenueMinor ?? (item.averageSellingPriceMinor != null && item.volumeMilli != null ? Math.round(item.averageSellingPriceMinor * item.volumeMilli / 1000) : 0);
    return {label: group?.name ?? String(item.categoryId), value: amount};
  }).filter((item) => item.value > 0).sort((a, b) => b.value - a.value);
}
