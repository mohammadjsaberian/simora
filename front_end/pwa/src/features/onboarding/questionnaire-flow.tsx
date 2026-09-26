"use client";

import {useMemo, useState} from "react";
import {ArrowLeft, ArrowRight, Check, CircleHelp, Sparkles} from "lucide-react";
import {useLocale, useTranslations} from "next-intl";
import {LoadingScreen} from "@/components/loading-screen";
import {GlassButton} from "@/components/ui/glass-button";
import {GlassCard} from "@/components/ui/glass-card";
import {GlassInput} from "@/components/ui/glass-input";
import {GlassChoiceCard, GlassMultiChoice} from "@/components/ui/glass-multi-choice";
import {GlassSelect} from "@/components/ui/glass-select";
import {MoneyInput} from "@/components/ui/money-input";
import {useBusinessProfile} from "@/features/business/hooks";
import {useAnswerQuestion, useCompleteQuestionnaire, useQuestionnaire, useSnapshot} from "@/features/business/state-hooks";
import type {DataQuality, Question, QuestionnaireMode} from "@/features/business/state-types";
import {useRouter} from "@/i18n/navigation";
import {cn} from "@/lib/utils";
import {moneyToApi} from "@/lib/money";
import {ApiError} from "@/services/api-client";
import {resolveQuestionPresentation} from "./question-presentation";
import {resolveBehaviorPresentationCopy} from "./behavior-presentation";
import {multiChoiceOtherText, multiChoiceSelectionValues, nextUnansweredQuestion, normalizeQuestionValue, questionnaireCurrency, questionInputValue, updateMultiChoiceOtherText, updateMultiChoiceSelections} from "./questionnaire-utils";

const OFFERING_GROUP_SCOPED_QUESTIONS = new Set([
  "offerings.average_price",
  "offerings.direct_cost",
  "offerings.volume",
  "offerings.volume_unit"
]);
const OFFERING_GROUP_NAME_MARKER = "__SIMORA_OFFERING_GROUP_NAME__";
const MONTHLY_PERIOD_MARKER = "__SIMORA_MONTHLY_PERIOD__";

function withOfferingGroupContext(baseTitle: string, questionID: string, groupName: string | undefined, labelUsesGroupName: boolean) {
  const name = groupName?.trim();
  if (!name || !OFFERING_GROUP_SCOPED_QUESTIONS.has(questionID) || labelUsesGroupName) return baseTitle;
  return `${baseTitle} — «${name}»`;
}

export function QuestionnaireFlow({mode, period, periodLabel}: {mode: QuestionnaireMode; period?: string; periodLabel?: string}) {
  const t = useTranslations("Questionnaire");
  const common = useTranslations("Common");
  const router = useRouter();
  const profile = useBusinessProfile();
  const snapshot = useSnapshot();
  const query = useQuestionnaire(mode, period);
  const answer = useAnswerQuestion(mode, period);
  const complete = useCompleteQuestionnaire(mode, period);
  const [error, setError] = useState("");
  const [activeQuestionId, setActiveQuestionId] = useState<string | null>(null);
  const [editingComplete, setEditingComplete] = useState(false);
  const questions = useMemo(() => query.data?.questions ?? [], [query.data?.questions]);
  const nextUnanswered = useMemo(() => nextUnansweredQuestion(questions), [questions]);
  const activeQuestionIndex = activeQuestionId ? questions.findIndex((question) => question.id === activeQuestionId) : -1;
  const cursor = activeQuestionIndex >= 0 ? activeQuestionIndex : nextUnanswered;

  if (query.isPending) return <LoadingScreen />;
  if (query.isError) return <QuestionnaireError onRetry={() => void query.refetch()} />;

  const state = query.data;
  if (!state) return null;
  const completion = !editingComplete && (cursor >= questions.length || state.status === "COMPLETE");
  const progress = state.totalCount ? Math.round((state.completedCount / state.totalCount) * 100) : 0;
  const currency = questionnaireCurrency(questions, snapshot.data?.profile?.currency ?? profile.data?.currency);
  const typeAnswer = questions.find((question) => question.id === "profile.type")?.answer?.value;
  const businessType = typeof typeAnswer === "string" ? typeAnswer : snapshot.data?.profile?.businessType;
  const subtypeAnswer = questions.find((question) => question.id === "profile.subtype")?.answer?.value;
  const businessSubtype = typeof subtypeAnswer === "string" ? subtypeAnswer : snapshot.data?.profile?.businessSubtype;
  const groupName = questions.find((question) => question.id === "offerings.group_name")?.answer?.value;
  const settingsQuestions = questions.filter((question) => ["profile.country", "profile.currency", "profile.timezone"].includes(question.id));

  async function submit(question: Question, value: unknown, quality: DataQuality) {
    setError("");
    try {
      const updated = await answer.mutateAsync({questionId: question.id, value, quality});
      if (activeQuestionId === question.id) {
        const updatedIndex = updated.questions.findIndex((item) => item.id === question.id);
        const nextQuestionID = updatedIndex >= 0 ? updated.questions[updatedIndex + 1]?.id : undefined;
        setActiveQuestionId(nextQuestionID ?? null);
        if (!nextQuestionID) setEditingComplete(false);
      }
    }
    catch (cause) { setError(cause instanceof ApiError ? cause.message : common("genericError")); }
  }

  function goBack() {
    if (cursor > 0) setActiveQuestionId(questions[cursor - 1].id);
  }

  async function finish() {
    setError("");
    try {
      await complete.mutateAsync();
      if (mode === "ONBOARDING") router.replace("/dashboard");
    } catch (cause) { setError(cause instanceof ApiError ? cause.message : common("genericError")); }
  }

  async function submitSettings(values: Record<string, string>) {
    setError("");
    try {
      for (const question of settingsQuestions) await answer.mutateAsync({questionId: question.id, value: values[question.id], quality: "EXACT"});
      setActiveQuestionId(null);
    } catch (cause) { setError(cause instanceof ApiError ? cause.message : common("genericError")); }
  }

  return (
    <div className="mx-auto w-full max-w-3xl">
      <div className="mb-6 flex items-center justify-between gap-4">
        <div><p className="text-xs font-semibold uppercase tracking-[0.16em] text-[var(--primary)]">{mode === "MONTHLY_CHECKIN" ? t("monthlyEyebrow", {period: periodLabel ?? state.period}) : t("eyebrow")}</p><p className="mt-1 text-sm text-[var(--muted-foreground)]">{t("progress", {completed: state.completedCount, total: state.totalCount})}</p></div>
        <span className="rounded-full bg-[var(--primary-soft)] px-3 py-1 text-xs font-bold text-[var(--primary)]">{progress}%</span>
      </div>
      <div className="mb-7 h-2 overflow-hidden rounded-full bg-[var(--surface-strong)]"><div className="h-full rounded-full bg-gradient-to-r from-[var(--primary)] to-[var(--secondary)] transition-all" style={{width: `${progress}%`}} /></div>

      <GlassCard className="soft-enter p-6 sm:p-10">
        {completion ? (
          <div className="text-center">
            <span className="mx-auto grid size-16 place-items-center rounded-3xl bg-[var(--primary-soft)] text-[var(--primary)]"><Sparkles className="size-7" /></span>
            <h1 className="mt-6 text-2xl font-bold">{state.status === "COMPLETE" ? t("completeTitle") : t("reviewTitle")}</h1>
            <p className="mx-auto mt-3 max-w-lg leading-7 text-[var(--muted-foreground)]">{mode === "MONTHLY_CHECKIN" ? t("monthlyCompleteBody", {period: periodLabel ?? state.period}) : t("completeBody")}</p>
            {error && <ErrorText text={error} />}
            {state.status !== "COMPLETE" ? <GlassButton className="mt-7" disabled={complete.isPending} onClick={() => void finish()}>{complete.isPending ? common("saving") : t(mode === "MONTHLY_CHECKIN" ? "completeMonthly" : "finish")}<Check className="size-4" /></GlassButton> : mode === "ONBOARDING" ? <GlassButton className="mt-7" onClick={() => router.replace("/dashboard")}>{t("dashboard")}<ArrowRight className="size-4 rtl:rotate-180" /></GlassButton> : <GlassButton className="mt-7" onClick={() => {setEditingComplete(true); setActiveQuestionId(questions[0]?.id ?? null);}}>{t("editMonthly")}</GlassButton>}
          </div>
        ) : ["profile.country", "profile.currency", "profile.timezone"].includes(questions[cursor].id) ? (
          <SettingsStep questions={settingsQuestions} profile={snapshot.data?.profile} pending={answer.isPending} error={error} canGoBack={cursor > 0} onBack={goBack} onSubmit={submitSettings} />
        ) : (
          <QuestionStep key={`${questions[cursor].id}:${currency ?? ""}:${businessType ?? ""}:${businessSubtype ?? ""}`} question={questions[cursor]} businessType={businessType} businessSubtype={businessSubtype} currency={currency} periodLabel={periodLabel} offeringGroupName={typeof groupName === "string" ? groupName : undefined} pending={answer.isPending} error={error} canGoBack={cursor > 0} onBack={goBack} onSubmit={submit} />
        )}
      </GlassCard>
    </div>
  );
}

export function QuestionStep({question, businessType, businessSubtype, currency, periodLabel, offeringGroupName, pending, error, canGoBack, onBack, onSubmit}: {question: Question; businessType?: string; businessSubtype?: string; currency?: string; periodLabel?: string; offeringGroupName?: string; pending: boolean; error: string; canGoBack: boolean; onBack(): void; onSubmit(question: Question, value: unknown, quality: DataQuality): Promise<void>}) {
  const t = useTranslations("Questionnaire");
  const presentationT = useTranslations("QuestionPresentation");
  const common = useTranslations("Common");
  const behaviorT = useTranslations("BehaviorPresentation");
  const presentation = resolveQuestionPresentation(question, businessType);
  const changeBand = ["economic.business_cost_inflation", "economic.selling_price_change", "monthly.cost_change_rate", "monthly.selling_price_change"].includes(question.id);
  const [value, setValue] = useState<unknown>(() => questionInputValue(question, currency, changeBand));
  const canContinue = question.type === "BOOLEAN" || (question.type === "MONEY" ? moneyToApi(String(value), currency) !== null : Array.isArray(value) ? value.length > 0 : String(value).trim() !== "");
  const choiceOptions = question.type === "BOOLEAN"
    ? [{value: "true", labelKey: "choice.yes", descriptionKey: undefined}, {value: "false", labelKey: "choice.no", descriptionKey: undefined}]
    : presentation.options;

  function optionLabel(key: string) { return t(key); }
  function normalizedValue() {return changeBand ? Number(value) : normalizeQuestionValue(question.type, value, currency);}
  const copyValues = {period: periodLabel ?? "", name: offeringGroupName ?? ""};
  const localizedBehavior = resolveBehaviorPresentationCopy(question.id, businessType, businessSubtype, behaviorT);
  const resolveBaseTitle = (values: typeof copyValues) => localizedBehavior?.label ?? (presentation.labelKey ? presentationT(presentation.labelKey, values) : t(question.labelKey, values));
  const baseTitle = resolveBaseTitle(copyValues);
  const labelUsesGroupName = OFFERING_GROUP_SCOPED_QUESTIONS.has(question.id)
    && resolveBaseTitle({...copyValues, name: OFFERING_GROUP_NAME_MARKER}).includes(OFFERING_GROUP_NAME_MARKER);
  const titleWithGroup = withOfferingGroupContext(baseTitle, question.id, offeringGroupName, labelUsesGroupName);
  const labelUsesPeriod = presentation.labelKey && question.id.startsWith("monthly.")
    ? resolveBaseTitle({...copyValues, period: MONTHLY_PERIOD_MARKER}).includes(MONTHLY_PERIOD_MARKER)
    : false;
  const title = presentation.labelKey && question.id.startsWith("monthly.") && periodLabel && !labelUsesPeriod ? `${titleWithGroup} · ${periodLabel}` : titleWithGroup;

  return (
    <div>
      <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.14em] text-[var(--primary)]"><CircleHelp className="size-4" />{t(`section.${question.section}`)}</div>
      {question.id === "behavior.cost_drivers" && <div className="mt-5 rounded-2xl bg-[var(--primary-soft)] p-4 text-sm leading-6 text-[var(--foreground)]">{behaviorT("intro")}</div>}
      {question.id === "financial.monthly_revenue" && <div className="mb-6 rounded-2xl bg-[var(--primary-soft)] p-4"><p className="font-bold">{t("baselineTitle")}</p><p className="mt-1 text-sm leading-6 text-[var(--muted-foreground)]">{t("baselineHint")}</p></div>}
      {question.id === "offerings.group_name" && <div className="mb-6 rounded-2xl bg-[var(--primary-soft)] p-4"><p className="font-bold">{t("offeringTransitionTitle")}</p><p className="mt-1 text-sm leading-6 text-[var(--muted-foreground)]">{t("offeringTransitionHint")}</p></div>}
      <h1 className="mt-4 text-2xl font-bold tracking-tight sm:text-3xl">{title}</h1>
      <p className="mt-3 leading-7 text-[var(--muted-foreground)]">{localizedBehavior?.hint ?? (presentation.hintKey ? presentationT(presentation.hintKey, copyValues) : t(question.hintKey, copyValues))}</p>
      {presentation.exampleKey && <p className="mt-2 text-sm leading-6 text-[var(--muted-foreground)]">{t(presentation.exampleKey)}</p>}
      <div className="mt-8">
        {(question.type === "SINGLE_CHOICE" || question.type === "BOOLEAN") && <div className="grid gap-3 sm:grid-cols-2">{choiceOptions.map((option) => {const selected = String(value) === option.value; return <GlassChoiceCard key={option.value} label={optionLabel(option.labelKey)} description={option.descriptionKey ? optionLabel(option.descriptionKey) : undefined} selected={selected} onClick={() => setValue(question.type === "BOOLEAN" ? option.value === "true" : option.value)} />;})}</div>}
        {question.type === "MULTI_CHOICE" && <><GlassMultiChoice ariaLabel={title} maxSelections={question.maxSelections} options={question.options.map((option) => ({value: option.value, label: optionLabel(option.labelKey)}))} value={multiChoiceSelectionValues(value)} onValueChange={(selections) => setValue(updateMultiChoiceSelections(value, selections))} />{question.maxSelections ? <p className="mt-3 text-sm text-[var(--muted-foreground)]">{t("selectionLimit", {count: question.maxSelections})}</p> : null}{question.allowOtherText && multiChoiceSelectionValues(value).includes("OTHER") ? <GlassInput autoFocus className="mt-3" maxLength={120} value={multiChoiceOtherText(value)} onChange={(event) => setValue(updateMultiChoiceOtherText(value, event.target.value))} placeholder={t("otherPlaceholder")} /> : null}</>}
        {question.type === "MONEY" && <MoneyInput autoFocus currency={currency} min="0" step="1" value={String(value)} onValueChange={setValue} placeholder={t("numberPlaceholder")} />}
        {question.type === "PERCENTAGE" && (changeBand ? <div className="grid gap-3 sm:grid-cols-2">{[[-500,"decrease"],[0,"stable"],[500,"upTo10"],[1500,"10to20"],[2500,"20to30"],[3500,"over30"]].map(([amount,key]) => {const selected = Number(value) === amount; return <button key={key} type="button" onClick={() => setValue(amount)} className={cn("rounded-2xl border p-4 text-start font-semibold", selected ? "border-[var(--primary)] bg-[var(--primary-soft)] text-[var(--primary)]" : "border-[var(--line)] bg-[var(--input)]")}>{t(`changeBand.${key}`)}</button>;})}</div> : <div className="relative"><GlassInput autoFocus className="pe-12" type="number" inputMode="decimal" step="0.01" value={String(value)} onChange={(event) => setValue(event.target.value)} placeholder={t("percentagePlaceholder")} /><span aria-hidden="true" className="pointer-events-none absolute inset-y-0 end-4 flex items-center font-semibold text-[var(--muted-foreground)]">%</span></div>)}
        {(question.type === "TEXT" || question.type === "NUMBER") && <GlassInput autoFocus type={question.type === "NUMBER" ? "number" : "text"} inputMode={question.type === "NUMBER" ? "decimal" : undefined} min={question.type === "NUMBER" ? 0 : undefined} step={question.type === "NUMBER" ? "1" : undefined} value={String(value)} onChange={(event) => setValue(event.target.value)} placeholder={question.type === "NUMBER" ? t("numberPlaceholder") : t("textPlaceholder")} />}
      </div>

      {error && <ErrorText text={error} />}
      <div className="mt-8 flex flex-wrap items-center justify-between gap-3">
        {canGoBack && <GlassButton variant="ghost" disabled={pending} onClick={onBack}><ArrowLeft className="size-4 rtl:rotate-180" />{common("back")}</GlassButton>}
        <div className="ms-auto flex flex-wrap items-center justify-end gap-2">
          {question.allowUnknown && <GlassButton variant="ghost" disabled={pending} onClick={() => void onSubmit(question, null, "UNKNOWN")}>{t("quality.unknown")}</GlassButton>}
          {question.importance !== "REQUIRED" && <GlassButton variant="ghost" disabled={pending} onClick={() => void onSubmit(question, null, "SKIPPED")}>{t("quality.skip")}</GlassButton>}
          <GlassButton disabled={pending || !canContinue} onClick={() => void onSubmit(question, normalizedValue(), question.answer?.quality === "APPROXIMATE" ? "APPROXIMATE" : "EXACT")}>{pending ? common("saving") : common("continue")}<ArrowRight className="size-4 rtl:rotate-180" /></GlassButton>
        </div>
      </div>
    </div>
  );
}

function SettingsStep({questions, profile, pending, error, canGoBack, onBack, onSubmit}: {questions: Question[]; profile?: {country?: string; currency: string; timezone: string}; pending: boolean; error: string; canGoBack: boolean; onBack(): void; onSubmit(values: Record<string, string>): Promise<void>}) {
  const t = useTranslations("Questionnaire"); const common = useTranslations("Common"); const locale = useLocale();
  const byID = (id: string) => questions.find((question) => question.id === id);
  const browserTimezone = typeof Intl !== "undefined" ? Intl.DateTimeFormat().resolvedOptions().timeZone : "UTC";
  const initialCountry = String(byID("profile.country")?.answer?.value ?? profile?.country ?? (locale === "fa-IR" ? "IR" : "ZZ"));
  const [country, setCountry] = useState(initialCountry);
  const [currency, setCurrency] = useState(String(byID("profile.currency")?.answer?.value ?? profile?.currency ?? (initialCountry === "IR" ? "IRR" : "USD")));
  const [timezone, setTimezone] = useState(String(byID("profile.timezone")?.answer?.value ?? profile?.timezone ?? (["Asia/Tehran","Asia/Dubai","Europe/Istanbul","UTC"].includes(browserTimezone) ? browserTimezone : "UTC")));
  const [editing, setEditing] = useState(false);
  const label = (question: Question | undefined, value: string) => question?.options.find((item) => item.value === value)?.labelKey ? t(question.options.find((item) => item.value === value)!.labelKey) : value;
  return <div><div className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.14em] text-[var(--primary)]"><CircleHelp className="size-4" />{t("section.IDENTITY")}</div><h1 className="mt-4 text-2xl font-bold sm:text-3xl">{t("settingsTitle")}</h1><p className="mt-3 text-[var(--muted-foreground)]">{t("settingsHint")}</p><div className="mt-8 rounded-2xl border border-[var(--line)] bg-[var(--input)] p-5"><div className="flex items-center justify-between gap-3"><p className="font-semibold">{label(byID("profile.country"),country)} · {label(byID("profile.currency"),currency)} · {label(byID("profile.timezone"),timezone)}</p><GlassButton variant="ghost" onClick={() => setEditing((value) => !value)}>{t("changeSettings")}</GlassButton></div>{editing && <div className="mt-5 grid gap-3 sm:grid-cols-3"><GlassSelect value={country} onChange={(event) => setCountry(event.target.value)}>{byID("profile.country")?.options.map((item) => <option key={item.value} value={item.value}>{t(item.labelKey)}</option>)}</GlassSelect><GlassSelect value={currency} onChange={(event) => setCurrency(event.target.value)}>{byID("profile.currency")?.options.map((item) => <option key={item.value} value={item.value}>{t(item.labelKey)}</option>)}</GlassSelect><GlassSelect value={timezone} onChange={(event) => setTimezone(event.target.value)}>{byID("profile.timezone")?.options.map((item) => <option key={item.value} value={item.value}>{t(item.labelKey)}</option>)}</GlassSelect></div>}</div>{error && <ErrorText text={error} />}<div className="mt-8 flex justify-between">{canGoBack && <GlassButton variant="ghost" disabled={pending} onClick={onBack}><ArrowLeft className="size-4 rtl:rotate-180" />{common("back")}</GlassButton>}<GlassButton className="ms-auto" disabled={pending} onClick={() => void onSubmit({"profile.country": country, "profile.currency": currency, "profile.timezone": timezone})}>{pending ? common("saving") : common("continue")}<ArrowRight className="size-4 rtl:rotate-180" /></GlassButton></div></div>;
}
function ErrorText({text}: {text: string}) {return <p role="alert" className="mt-6 rounded-2xl bg-[var(--danger-soft)] px-4 py-3 text-sm text-[var(--danger)]">{text}</p>}
function QuestionnaireError({onRetry}: {onRetry(): void}) {const t = useTranslations("Questionnaire"); return <GlassCard className="p-8 text-center"><p>{t("loadError")}</p><GlassButton className="mt-5" onClick={onRetry}>{t("retry")}</GlassButton></GlassCard>}
