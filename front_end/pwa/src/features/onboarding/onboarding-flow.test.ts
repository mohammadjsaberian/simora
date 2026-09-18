import {describe, expect, it} from "vitest";
import {nextSetupStep, previousSetupStep, setupProgress} from "./onboarding-flow";
import {createBusinessNameSchema, createBusinessSettingsSchema} from "./setup-schema";

describe("business onboarding flow", () => {
  it("moves through the four setup steps without overflowing", () => {
    expect(nextSetupStep("name")).toBe("kind");
    expect(nextSetupStep("kind")).toBe("settings");
    expect(nextSetupStep("settings")).toBe("complete");
    expect(nextSetupStep("complete")).toBe("complete");
    expect(previousSetupStep("complete")).toBe("settings");
    expect(setupProgress("complete")).toBe(4);
  });

  it("requires a meaningful name and structured settings", () => {
    expect(createBusinessNameSchema("invalid").safeParse("ab").success).toBe(false);
    const settings = createBusinessSettingsSchema({country: "country", currency: "currency", timezone: "timezone"});
    expect(settings.safeParse({country: "IR", currency: "IRR", timezone: "Asia/Tehran"}).success).toBe(true);
    expect(settings.safeParse({country: "Iran", currency: "rial", timezone: ""}).success).toBe(false);
  });
});
