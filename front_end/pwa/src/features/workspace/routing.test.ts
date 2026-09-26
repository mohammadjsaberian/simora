import {describe, expect, it} from "vitest";
import {postRegistrationRoute, resolveWorkspaceRoute} from "./routing";

describe("workspace routing", () => {
  it("sends successful registration into onboarding", () => {
    expect(postRegistrationRoute).toBe("/setup");
  });
  it("sends unauthenticated users to login", () => {
    expect(resolveWorkspaceRoute(false, "missing")).toBe("/login");
  });

  it("sends missing or incomplete profiles to setup", () => {
    expect(resolveWorkspaceRoute(true, "missing")).toBe("/setup");
    expect(resolveWorkspaceRoute(true, "incomplete")).toBe("/setup");
  });

  it("uses dashboard as the completed workspace entry", () => {
    expect(resolveWorkspaceRoute(true, "complete")).toBe("/dashboard");
  });
});
