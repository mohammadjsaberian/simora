export const BEHAVIOR_PRESENTATION_BY_QUESTION = {
  "behavior.cost_drivers": {
    concept: "costDrivers",
    labelKey: "template.costDrivers.label",
    hintKey: "template.costDrivers.hint",
    fallbackLabelKey: "fallback.costDrivers.label",
    fallbackHintKey: "fallback.costDrivers.hint"
  },
  "behavior.cost_impact_lag": {
    concept: "costImpactLag",
    labelKey: "template.costImpactLag.label",
    hintKey: "template.costImpactLag.hint",
    fallbackLabelKey: "fallback.costImpactLag.label",
    fallbackHintKey: "fallback.costImpactLag.hint"
  },
  "behavior.repricing_lag": {
    concept: "repricingLag",
    labelKey: "template.repricingLag.label",
    hintKey: "template.repricingLag.hint",
    fallbackLabelKey: "fallback.repricingLag.label",
    fallbackHintKey: "fallback.repricingLag.hint"
  },
  "behavior.capacity_flexibility": {
    concept: "capacityFlexibility",
    labelKey: "template.capacityFlexibility.label",
    hintKey: "template.capacityFlexibility.hint",
    fallbackLabelKey: "fallback.capacityFlexibility.label",
    fallbackHintKey: "fallback.capacityFlexibility.hint"
  },
  "behavior.critical_resource_dependency": {
    concept: "criticalResourceDependency",
    labelKey: "template.criticalResourceDependency.label",
    hintKey: "template.criticalResourceDependency.hint",
    fallbackLabelKey: "fallback.criticalResourceDependency.label",
    fallbackHintKey: "fallback.criticalResourceDependency.hint"
  }
} as const;

export type BehaviorPresentation = typeof BEHAVIOR_PRESENTATION_BY_QUESTION[keyof typeof BEHAVIOR_PRESENTATION_BY_QUESTION];

export function behaviorPresentation(questionID: string): BehaviorPresentation | undefined {
  return BEHAVIOR_PRESENTATION_BY_QUESTION[questionID as keyof typeof BEHAVIOR_PRESENTATION_BY_QUESTION];
}

export function behaviorTermsPath(businessType?: string, businessSubtype?: string) {
  return `terms.${businessType || "OTHER"}.${businessSubtype || "OTHER"}`;
}

interface BehaviorTranslator {
  (key: string, values?: Record<string, string>): string;
  has(key: string): boolean;
}

export function resolveBehaviorPresentationCopy(questionID: string, businessType: string | undefined, businessSubtype: string | undefined, t: BehaviorTranslator) {
  const presentation = behaviorPresentation(questionID);
  if (!presentation) return undefined;
  const termsPath = behaviorTermsPath(businessType, businessSubtype);
  if (termsPath === "terms.OTHER.OTHER") {
    return {label: t(presentation.fallbackLabelKey), hint: t(presentation.fallbackHintKey)};
  }
  const term = (name: "costContext" | "costChange" | "priceTarget" | "capacityDemand" | "capacityResources" | "criticalResources") => {
    const key = `${termsPath}.${name}`;
    return t(t.has(key) ? key : `terms.OTHER.OTHER.${name}`);
  };
  const values = {
    costContext: term("costContext"),
    costChange: term("costChange"),
    priceTarget: term("priceTarget"),
    capacityDemand: term("capacityDemand"),
    capacityResources: term("capacityResources"),
    criticalResources: term("criticalResources")
  };
  return {label: t(presentation.labelKey, values), hint: t(presentation.hintKey, values)};
}
