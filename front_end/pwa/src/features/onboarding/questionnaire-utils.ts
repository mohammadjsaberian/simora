import type {Question, QuestionType} from "@/features/business/state-types";
import {moneyInputValueFromApi, moneyToApi} from "../../lib/money";

export function nextUnansweredQuestion(questions: Question[]) {
  const index = questions.findIndex((question) => !question.answer);
  return index >= 0 ? index : questions.length;
}

export function percentageInputValueFromApi(raw: unknown) {
  if (raw === undefined || raw === null || raw === "") return "";
  const basisPoints = Number(raw);
  return Number.isFinite(basisPoints) ? basisPoints / 100 : raw;
}

export function questionInputValue(question: Question, currency?: string, changeBand = false) {
  if (question.type === "MONEY") return moneyInputValueFromApi(question.answer?.value, currency);
  if (question.type === "PERCENTAGE") return changeBand ? question.answer?.value ?? "" : percentageInputValueFromApi(question.answer?.value);
  if (question.type === "MULTI_CHOICE") return Array.isArray(question.answer?.value) ? [...question.answer.value] : [];
  return question.answer?.value ?? "";
}

export function multiChoiceSelectionValues(raw: unknown) {
  if (!Array.isArray(raw)) return [];
  return raw.filter((value): value is string => typeof value === "string").map((value) => value.startsWith("OTHER:") ? "OTHER" : value);
}

export function multiChoiceOtherText(raw: unknown) {
  if (!Array.isArray(raw)) return "";
  const other = raw.find((value): value is string => typeof value === "string" && value.startsWith("OTHER:"));
  return other ? other.slice("OTHER:".length) : "";
}

export function updateMultiChoiceSelections(raw: unknown, selections: string[]) {
  const otherText = multiChoiceOtherText(raw).trim();
  return selections.map((value) => value === "OTHER" && otherText ? `OTHER:${otherText}` : value);
}

export function updateMultiChoiceOtherText(raw: unknown, text: string) {
  return multiChoiceSelectionValues(raw).map((value) => value === "OTHER" && text.trim() ? `OTHER:${text}` : value);
}

export function questionnaireCurrency(questions: Question[], fallback?: string) {
  const answer = questions.find((question) => question.id === "profile.currency")?.answer?.value;
  return typeof answer === "string" && answer ? answer : fallback;
}

export function normalizeQuestionValue(type: QuestionType, raw: unknown, currency?: string) {
  if (!["NUMBER", "MONEY", "PERCENTAGE"].includes(type)) return raw;
  if (type === "MONEY") return moneyToApi(String(raw), currency) ?? raw;
  const parsed = Number(raw);
  if (!Number.isFinite(parsed)) return raw;
  if (type === "PERCENTAGE") return Math.round(parsed * 100);
  if (type === "NUMBER") return Math.round(parsed * 1000);
  return raw;
}
