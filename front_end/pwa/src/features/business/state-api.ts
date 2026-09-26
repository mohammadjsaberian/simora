import {apiRequest} from "@/services/api-client";
import type {BusinessSnapshot, CategoryEconomics, CategoryEconomicsInput, DataQuality, Observation, ObservationDomain, ObservationInput, Questionnaire, QuestionnaireMode} from "./state-types";

const query = (period?: string) => period ? `?period=${encodeURIComponent(period)}` : "";
export const stateApi = {
  questionnaire: (mode: QuestionnaireMode, period?: string) => apiRequest<Questionnaire>(`/business/questionnaires/${mode}${query(period)}`),
  answer: (mode: QuestionnaireMode, questionId: string, value: unknown, quality: DataQuality, period?: string) => apiRequest<Questionnaire>(`/business/questionnaires/${mode}/answers/${encodeURIComponent(questionId)}${query(period)}`, {method: "PUT", body: JSON.stringify({value, quality})}),
  complete: (mode: QuestionnaireMode, period?: string) => apiRequest<Questionnaire>(`/business/questionnaires/${mode}/complete${query(period)}`, {method: "POST"}),
  snapshot: () => apiRequest<BusinessSnapshot>("/business/snapshot"),
  observations: (domain?: ObservationDomain, period?: string) => {
    const params = new URLSearchParams(); if (domain) params.set("domain", domain); if (period) params.set("period", period);
    return apiRequest<Observation[]>(`/business/observations${params.size ? `?${params}` : ""}`);
  },
  upsertObservation: (input: ObservationInput) => apiRequest<Observation>("/business/observations", {method: "PUT", body: JSON.stringify(input)}),
  categoryEconomics: (period?: string) => apiRequest<CategoryEconomics[]>(`/business/category-economics${query(period)}`),
  upsertCategoryEconomics: (input: CategoryEconomicsInput) => apiRequest<CategoryEconomics>("/business/category-economics", {method: "PUT", body: JSON.stringify(input)})
};
