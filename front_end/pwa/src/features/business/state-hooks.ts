import {useMutation, useQuery, useQueryClient} from "@tanstack/react-query";
import {stateApi} from "./state-api";
import type {CategoryEconomicsInput, DataQuality, ObservationDomain, ObservationInput, QuestionnaireMode} from "./state-types";

export const snapshotKey = ["business-snapshot"] as const;
export function useSnapshot() {return useQuery({queryKey: snapshotKey, queryFn: stateApi.snapshot});}
export function useQuestionnaire(mode: QuestionnaireMode, period?: string) {return useQuery({queryKey: ["questionnaire", mode, period ?? ""], queryFn: () => stateApi.questionnaire(mode, period), retry: 3});}
export function useAnswerQuestion(mode: QuestionnaireMode, period?: string) {const client = useQueryClient(); return useMutation({mutationFn: ({questionId, value, quality}: {questionId: string; value: unknown; quality: DataQuality}) => stateApi.answer(mode, questionId, value, quality, period), onSuccess: async (data, variables) => {client.setQueryData(["questionnaire", mode, period ?? ""], data); if (mode === "MONTHLY_CHECKIN" || variables.questionId.startsWith("behavior.")) await client.invalidateQueries({queryKey: snapshotKey});}});}
export function useCompleteQuestionnaire(mode: QuestionnaireMode, period?: string) {const client = useQueryClient(); return useMutation({mutationFn: () => stateApi.complete(mode, period), onSuccess: async (data) => {client.setQueryData(["questionnaire", mode, period ?? ""], data); await client.invalidateQueries({queryKey: snapshotKey});}});}
export function useObservations(domain?: ObservationDomain) {return useQuery({queryKey: ["observations", domain ?? ""], queryFn: () => stateApi.observations(domain)});}
export function useUpsertObservation() {const client = useQueryClient(); return useMutation({mutationFn: (input: ObservationInput) => stateApi.upsertObservation(input), onSuccess: async () => {await client.invalidateQueries({queryKey: ["observations"]}); await client.invalidateQueries({queryKey: snapshotKey});}});}
export function useCategoryEconomics() {return useQuery({queryKey: ["category-economics"], queryFn: () => stateApi.categoryEconomics()});}
export function useUpsertCategoryEconomics() {const client = useQueryClient(); return useMutation({mutationFn: (input: CategoryEconomicsInput) => stateApi.upsertCategoryEconomics(input), onSuccess: async () => {await client.invalidateQueries({queryKey: ["category-economics"]}); await client.invalidateQueries({queryKey: snapshotKey});}});}
