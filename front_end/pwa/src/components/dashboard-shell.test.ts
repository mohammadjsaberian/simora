import {describe, expect, it} from "vitest";
import {monthlyUpdateNeedsAction, panelNavigationSections} from "./dashboard-navigation";

describe("panel recurring-data navigation", () => {
  it("uses Monthly Updates as the only primary recurring-data entry", () => {
    const keys = panelNavigationSections.flatMap((section) => section.items.map((item) => item.key));
    expect(keys).toContain("monthlyCheckin");
    for (const duplicateEntry of ["customers", "revenue", "costs", "pricing", "demand", "capacity", "marketing", "economicContext"]) {
      expect(keys).not.toContain(duplicateEntry);
    }
  });

  it.each(["DUE", "IN_PROGRESS", "OVERDUE"] as const)("shows an action badge for %s", (status) => {
    expect(monthlyUpdateNeedsAction(status)).toBe(true);
  });

  it("does not show an action badge after completion", () => {
    expect(monthlyUpdateNeedsAction("COMPLETE")).toBe(false);
  });
});
