export const setupSteps = ["name", "kind", "settings", "complete"] as const;
export type SetupStep = (typeof setupSteps)[number];

export function nextSetupStep(step: SetupStep): SetupStep {
  return setupSteps[Math.min(setupSteps.indexOf(step) + 1, setupSteps.length - 1)];
}

export function previousSetupStep(step: SetupStep): SetupStep {
  return setupSteps[Math.max(setupSteps.indexOf(step) - 1, 0)];
}

export function setupProgress(step: SetupStep) {
  return setupSteps.indexOf(step) + 1;
}
