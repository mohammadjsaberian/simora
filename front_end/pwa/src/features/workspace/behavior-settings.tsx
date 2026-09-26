"use client";

import {useMemo, useState} from "react";
import {Pencil} from "lucide-react";
import {useLocale, useTranslations} from "next-intl";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {useAnswerQuestion, useQuestionnaire, useSnapshot} from "@/features/business/state-hooks";
import type {BehaviorProfile, DataQuality, Question} from "@/features/business/state-types";
import {resolveBehaviorPresentationCopy} from "@/features/onboarding/behavior-presentation";
import {QuestionStep} from "@/features/onboarding/questionnaire-flow";
import {ApiError} from "@/services/api-client";

export interface BehaviorSettingsView {
  mode: "SUMMARY" | "EDIT";
  index: number;
  saved: boolean;
}

export type BehaviorSettingsEvent = {type: "EDIT"} | {type: "BACK"} | {type: "ANSWER_SAVED"; questionCount: number};

export const initialBehaviorSettingsView: BehaviorSettingsView = {mode: "SUMMARY", index: 0, saved: false};

export function transitionBehaviorSettings(view: BehaviorSettingsView, event: BehaviorSettingsEvent): BehaviorSettingsView {
  if (event.type === "EDIT") return {mode: "EDIT", index: 0, saved: false};
  if (event.type === "BACK") return {...view, index: Math.max(0, view.index - 1), saved: false};
  if (view.index < event.questionCount - 1) return {...view, index: view.index + 1, saved: false};
  return {mode: "SUMMARY", index: 0, saved: true};
}

const behaviorQuestionIDs = [
  "behavior.cost_drivers",
  "behavior.cost_impact_lag",
  "behavior.repricing_lag",
  "behavior.capacity_flexibility",
  "behavior.critical_resource_dependency"
] as const;

export function BehaviorSettings() {
  const t = useTranslations("BehaviorSettings");
  const common = useTranslations("Common");
  const query = useQuestionnaire("ONBOARDING");
  const snapshot = useSnapshot();
  const answer = useAnswerQuestion("ONBOARDING");
  const questions = useMemo(() => query.data?.questions.filter((question) => question.id.startsWith("behavior.")) ?? [], [query.data?.questions]);
  const [view, setView] = useState<BehaviorSettingsView>(initialBehaviorSettingsView);
  const [error, setError] = useState("");
  const question = questions[Math.min(view.index, Math.max(questions.length - 1, 0))];
  const profile = snapshot.data?.profile;
  const behavior = snapshot.data?.behaviorProfile;

  async function submit(current: Question, value: unknown, quality: DataQuality) {
    setError("");
    try {
      await answer.mutateAsync({questionId: current.id, value, quality});
      setView((currentView) => transitionBehaviorSettings(currentView, {type: "ANSWER_SAVED", questionCount: questions.length}));
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : common("genericError"));
    }
  }

  const header = <>
    <p className="text-xs font-semibold uppercase tracking-[.16em] text-[var(--primary)]">{t("eyebrow")}</p>
    <h1 className="mt-2 text-3xl font-bold">{t(view.mode === "EDIT" ? "editTitle" : "title")}</h1>
    <p className="mt-3 text-[var(--muted-foreground)]">{t("subtitle")}</p>
  </>;

  if (view.mode === "EDIT") {
    return <section>{header}{query.isPending || !question ? null : <GlassCard className="mt-6 p-6 sm:p-8"><QuestionStep
      key={`${question.id}:${question.answer?.observedAt ?? ""}`}
      question={question}
      businessType={profile?.businessType}
      businessSubtype={profile?.businessSubtype}
      currency={profile?.currency}
      pending={answer.isPending}
      error={error}
      canGoBack={view.index > 0}
      onBack={() => setView((current) => transitionBehaviorSettings(current, {type: "BACK"}))}
      onSubmit={submit}
    /></GlassCard>}</section>;
  }

  return <section>
    <div className="flex flex-col items-start justify-between gap-5 sm:flex-row sm:items-end"><div>{header}</div><GlassButton onClick={() => setView((current) => transitionBehaviorSettings(current, {type: "EDIT"}))}><Pencil className="size-4" />{t("edit")}</GlassButton></div>
    {view.saved && <p role="status" className="mt-5 rounded-2xl bg-[var(--primary-soft)] px-4 py-3 text-sm text-[var(--primary)]">{t("saved")}</p>}
    <BehaviorSummary profile={behavior} businessType={profile?.businessType} businessSubtype={profile?.businessSubtype} />
  </section>;
}

export function BehaviorSummary({profile, businessType, businessSubtype}: {profile?: BehaviorProfile; businessType?: string; businessSubtype?: string}) {
  const t = useTranslations("BehaviorSettings");
  const questionnaireT = useTranslations("Questionnaire");
  const behaviorT = useTranslations("BehaviorPresentation");
  const locale = useLocale();
  const option = (group: string, answerValue: string) => answerValue && questionnaireT.has(`behavior.option.${group}.${answerValue}`) ? questionnaireT(`behavior.option.${group}.${answerValue}`) : t("notProvided");
  const drivers = profile?.costDrivers.map((driver) => {
    const label = questionnaireT.has(`behavior.costDriver.${driver}`) ? questionnaireT(`behavior.costDriver.${driver}`) : driver;
    return driver === "OTHER" && profile.costDriversOther ? `${label}: ${profile.costDriversOther}` : label;
  }) ?? [];
  const values: Record<(typeof behaviorQuestionIDs)[number], string> = {
    "behavior.cost_drivers": drivers.length ? new Intl.ListFormat(locale, {style: "long", type: "conjunction"}).format(drivers) : t("notProvided"),
    "behavior.cost_impact_lag": option("costImpactLag", profile?.costImpactLag ?? ""),
    "behavior.repricing_lag": option("repricingLag", profile?.repricingLag ?? ""),
    "behavior.capacity_flexibility": option("capacityFlexibility", profile?.capacityFlexibility ?? ""),
    "behavior.critical_resource_dependency": option("dependency", profile?.criticalResourceDependency ?? "")
  };
  return <div data-testid="behavior-summary" className="mt-8 grid gap-4 sm:grid-cols-2">{behaviorQuestionIDs.map((id) => {
    const copy = resolveBehaviorPresentationCopy(id, businessType, businessSubtype, behaviorT);
    return <GlassCard key={id} className="p-5"><p className="text-sm leading-6 text-[var(--muted-foreground)]">{copy?.label}</p><p className="mt-3 font-bold">{values[id]}</p></GlassCard>;
  })}</div>;
}
