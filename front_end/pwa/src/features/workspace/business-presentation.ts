export interface ActivityPresentation {
  unit: string;
  metricLabel: string;
  capacityMeaningful: boolean;
  configurableUnits?: string[];
}

export function activityPresentation(businessType?: string, businessModel?: string): ActivityPresentation {
  switch (businessType) {
    case "RETAIL": return {unit: "TRANSACTIONS", metricLabel: "activity.RETAIL", capacityMeaningful: true};
    case "SERVICES": return {unit: "SERVICES", metricLabel: "activity.SERVICES", capacityMeaningful: true};
    case "FOOD_AND_BEVERAGE": return {unit: "ORDERS", metricLabel: "activity.FOOD_AND_BEVERAGE", capacityMeaningful: true};
    case "HEALTHCARE": return {unit: "PATIENT_VISITS", metricLabel: "activity.HEALTHCARE", capacityMeaningful: true};
    case "EDUCATION": return {unit: "STUDENTS", metricLabel: "activity.EDUCATION", capacityMeaningful: true};
    case "MANUFACTURING": return {unit: "UNITS_PRODUCED", metricLabel: "activity.MANUFACTURING", capacityMeaningful: true, configurableUnits: ["PIECE", "KG", "TON", "LITER", "METER", "M2", "PACKAGE"]};
    case "TRANSPORTATION": return {unit: "TRIPS", metricLabel: "activity.TRANSPORTATION", capacityMeaningful: true};
    case "CONSTRUCTION": return {unit: "PROJECTS", metricLabel: "activity.CONSTRUCTION", capacityMeaningful: true};
    case "HOSPITALITY": return {unit: "BOOKINGS", metricLabel: "activity.HOSPITALITY", capacityMeaningful: true};
    case "PROFESSIONAL_SERVICES": return {unit: "PROJECTS", metricLabel: "activity.PROFESSIONAL_SERVICES", capacityMeaningful: true};
    case "AGRICULTURE": return {unit: "UNITS_PRODUCED", metricLabel: "activity.AGRICULTURE", capacityMeaningful: true, configurableUnits: ["KG", "TON", "LITER", "PIECE", "PACKAGE"]};
    case "ENTERTAINMENT_MEDIA": return {unit: "PROJECTS", metricLabel: "activity.ENTERTAINMENT_MEDIA", capacityMeaningful: true};
    case "TECHNOLOGY": return {unit: businessModel === "SUBSCRIPTION" ? "SUBSCRIPTIONS" : "CUSTOMERS", metricLabel: businessModel === "SUBSCRIPTION" ? "activity.TECHNOLOGY_SUBSCRIPTION" : "activity.TECHNOLOGY", capacityMeaningful: false};
    default: return {unit: "UNITS", metricLabel: "activity.OTHER", capacityMeaningful: false, configurableUnits: ["PIECE", "KG", "TON", "LITER", "METER", "M2", "PACKAGE"]};
  }
}

export function customerUnit(businessType?: string, businessModel?: string) {
  if (businessType === "HEALTHCARE") return "PATIENTS";
  if (businessType === "EDUCATION") return "STUDENTS";
  if (businessType === "TECHNOLOGY" && businessModel === "SUBSCRIPTION") return "ACTIVE_CUSTOMERS";
  return "CUSTOMERS";
}
