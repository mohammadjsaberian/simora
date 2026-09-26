import type {Question, QuestionOption} from "@/features/business/state-types";

export const PRESENTED_BUSINESS_TYPES = [
  "RETAIL", "SERVICES", "MANUFACTURING", "FOOD_AND_BEVERAGE", "TECHNOLOGY", "HEALTHCARE", "EDUCATION",
  "CONSTRUCTION", "TRANSPORTATION", "HOSPITALITY", "PROFESSIONAL_SERVICES", "AGRICULTURE", "ENTERTAINMENT_MEDIA"
] as const;

type PresentedBusinessType = typeof PRESENTED_BUSINESS_TYPES[number];
type PresentationName = "offeringVolume" | "directCost" | "capacity" | "activeCustomers" | "monthlyVolume" | "monthlyCustomers";

interface PresentedQuestionOption extends QuestionOption {
  descriptionKey?: string;
}

const presentationByQuestion: Partial<Record<string, PresentationName>> = {
  "offerings.volume": "offeringVolume",
  "offerings.direct_cost": "directCost",
  "operations.capacity": "capacity",
  "customers.active": "activeCustomers",
  "monthly.volume": "monthlyVolume",
  "monthly.capacity": "capacity"
};

const unitPriority: Record<PresentedBusinessType, string[]> = {
  RETAIL: ["UNITS", "ORDERS", "TRANSACTIONS", "CUSTOMERS"],
  SERVICES: ["CUSTOMERS", "SESSIONS", "HOURS", "PROJECTS"],
  MANUFACTURING: ["UNITS_PRODUCED", "BATCHES", "UNITS"],
  FOOD_AND_BEVERAGE: ["ORDERS", "CUSTOMERS", "TRANSACTIONS"],
  TECHNOLOGY: ["SUBSCRIPTIONS", "CUSTOMERS", "TRANSACTIONS"],
  HEALTHCARE: ["PATIENT_VISITS", "APPOINTMENTS", "TREATMENTS"],
  EDUCATION: ["STUDENTS", "ENROLLMENTS", "CLASSES", "SESSIONS"],
  CONSTRUCTION: ["PROJECTS"],
  TRANSPORTATION: ["ORDERS", "TRANSACTIONS"],
  HOSPITALITY: ["BOOKINGS", "CUSTOMERS"],
  PROFESSIONAL_SERVICES: ["CLIENTS", "PROJECTS", "HOURS"],
  AGRICULTURE: ["UNITS", "UNITS_PRODUCED", "BATCHES"],
  ENTERTAINMENT_MEDIA: ["PROJECTS", "BOOKINGS", "HOURS"]
};

const monthlyUnitPriority: Record<PresentedBusinessType, string[]> = {
  ...unitPriority,
  HEALTHCARE: ["PATIENT_VISITS", "TREATMENTS", "APPOINTMENTS"]
};

function presentedType(value?: string): PresentedBusinessType | null {
  return PRESENTED_BUSINESS_TYPES.includes(value as PresentedBusinessType) ? value as PresentedBusinessType : null;
}

function prioritizeOptions(options: QuestionOption[], businessType: PresentedBusinessType, priorities = unitPriority) {
  const priority = new Map(priorities[businessType].map((value, index) => [value, index]));
  return options
    .map((option, index) => ({option, index}))
    .sort((left, right) => (priority.get(left.option.value) ?? Number.MAX_SAFE_INTEGER) - (priority.get(right.option.value) ?? Number.MAX_SAFE_INTEGER) || left.index - right.index)
    .map(({option}) => option);
}

function relevantUnitOptions(options: QuestionOption[], businessType: PresentedBusinessType) {
  const relevant = new Set(unitPriority[businessType]);
  const filtered = options.filter((option) => relevant.has(option.value));
  return filtered.length ? prioritizeOptions(filtered, businessType) : prioritizeOptions(options, businessType);
}

function activityUnitOptions(options: QuestionOption[]): PresentedQuestionOption[] {
  return options.map((option) => ({
    ...option,
    labelKey: `activityUnit.${option.value}.label`,
    descriptionKey: `activityUnit.${option.value}.description`
  }));
}

function granularityOptions(options: QuestionOption[]): PresentedQuestionOption[] {
  return options
    .filter((option) => option.value === "CATEGORY" || option.value === "DETAILED")
    .map((option) => ({...option, descriptionKey: `granularityDescription.${option.value}`}));
}

export interface QuestionPresentation {
  labelKey?: string;
  hintKey?: string;
  exampleKey?: string;
  options: PresentedQuestionOption[];
}

export function resolveQuestionPresentation(question: Question, businessType?: string): QuestionPresentation {
  const type = presentedType(businessType);
  const name = type
    ? question.id === "monthly.customers" && type === "HEALTHCARE"
      ? "monthlyCustomers"
      : presentationByQuestion[question.id]
    : undefined;
  let options: PresentedQuestionOption[] = question.options;
  if (question.id === "offerings.granularity") options = granularityOptions(question.options);
  if (question.id === "offerings.volume_unit") options = activityUnitOptions(type ? relevantUnitOptions(question.options, type) : question.options);
  if (question.id === "monthly.volume_unit" && type) options = prioritizeOptions(question.options, type, monthlyUnitPriority);

  return {
    labelKey: name ? `${type}.${name}.label` : undefined,
    hintKey: name ? `${type}.${name}.hint` : undefined,
    exampleKey: question.id === "cost.raw_material_monthly" && type === "FOOD_AND_BEVERAGE"
      ? "contextExample.rawMaterial.FOOD_AND_BEVERAGE"
      : question.id === "cost.inventory_purchase_monthly" && type === "RETAIL"
        ? "contextExample.inventoryPurchase.RETAIL"
        : undefined,
    options
  };
}
