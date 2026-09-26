import {renderToStaticMarkup} from "react-dom/server";
import {NextIntlClientProvider} from "next-intl";
import {describe, expect, it, vi} from "vitest";
import en from "../../../messages/en-US.json";
import fa from "../../../messages/fa-IR.json";
import type {Question} from "@/features/business/state-types";
import {QuestionStep} from "./questionnaire-flow";

vi.mock("@/i18n/navigation", () => ({useRouter: () => ({replace: vi.fn()})}));

const noop = vi.fn(async () => undefined);

function renderQuestion(question: Question, props: {locale?: "fa-IR" | "en-US"; businessType?: string; businessSubtype?: string; offeringGroupName?: string; periodLabel?: string} = {}) {
  const locale = props.locale ?? "fa-IR";
  return renderToStaticMarkup(
    <NextIntlClientProvider locale={locale} messages={locale === "fa-IR" ? fa : en}>
      <QuestionStep
        question={question}
        businessType={props.businessType}
        businessSubtype={props.businessSubtype}
        offeringGroupName={props.offeringGroupName}
        periodLabel={props.periodLabel}
        pending={false}
        error=""
        canGoBack
        onBack={() => undefined}
        onSubmit={noop}
      />
    </NextIntlClientProvider>
  );
}

const capacityQuestion: Question = {
  id: "behavior.capacity_flexibility",
  type: "SINGLE_CHOICE",
  labelKey: "behavior.question.capacityFlexibility",
  hintKey: "behavior.hint.capacityFlexibility",
  section: "BEHAVIOR",
  importance: "RECOMMENDED",
  options: ["VERY_LOW", "LOW", "MEDIUM", "HIGH"].map((value) => ({value, labelKey: `behavior.option.capacityFlexibility.${value}`})),
  allowUnknown: false,
  allowApproximate: false
};

const behaviorQuestions: Question[] = [
  {
    ...capacityQuestion,
    id: "behavior.cost_drivers",
    type: "MULTI_CHOICE",
    labelKey: "behavior.question.costDrivers",
    hintKey: "behavior.hint.costDrivers",
    options: [{value: "FOOD_INPUTS", labelKey: "behavior.costDriver.FOOD_INPUTS"}]
  },
  {
    ...capacityQuestion,
    id: "behavior.cost_impact_lag",
    labelKey: "behavior.question.costImpactLag",
    hintKey: "behavior.hint.costImpactLag",
    options: [{value: "IMMEDIATE", labelKey: "behavior.option.costImpactLag.IMMEDIATE"}]
  },
  {
    ...capacityQuestion,
    id: "behavior.repricing_lag",
    labelKey: "behavior.question.repricingLag",
    hintKey: "behavior.hint.repricingLag",
    options: [{value: "IMMEDIATE", labelKey: "behavior.option.repricingLag.IMMEDIATE"}]
  },
  capacityQuestion,
  {
    ...capacityQuestion,
    id: "behavior.critical_resource_dependency",
    labelKey: "behavior.question.criticalResourceDependency",
    hintKey: "behavior.hint.criticalResourceDependency",
    options: [{value: "HIGH", labelKey: "behavior.option.dependency.HIGH"}]
  }
];

describe("onboarding question rendering regressions", () => {
  it.each([
    {
      locale: "fa-IR" as const,
      label: "اگر تعداد سفارش‌ها بیشتر شود، آشپزخانه، فضای پذیرش و تیم فعلی چقدر ظرفیت پاسخ‌گویی بیشتر دارد؟",
      hint: "فقط نیروی انسانی، تجهیزات، فضا، سامانه‌ها و ساعات کاری فعلی را در نظر بگیرید.",
      options: ["بسیار کم", "کم", "متوسط", "زیاد"]
    },
    {
      locale: "en-US" as const,
      label: "If the number of orders increases, how much more can the current kitchen, floor space, and team handle?",
      hint: "Consider current people, equipment, space, systems, and working hours only.",
      options: ["Very low", "Low", "Medium", "High"]
    }
  ])("renders localized capacity copy and four separate styled choices in $locale", ({locale, label, hint, options}) => {
    const html = renderQuestion(capacityQuestion, {locale, businessType: "FOOD_AND_BEVERAGE", businessSubtype: "RESTAURANT"});

    expect(html).toContain(label);
    expect(html).toContain(hint);
    expect(html).not.toContain("BehaviorPresentation.");
    for (const option of options) expect(html).toContain(`>${option}</span>`);
    expect((html.match(/<button[^>]+aria-pressed="false"/g) ?? [])).toHaveLength(4);
    expect(html).toContain('class="grid gap-3 sm:grid-cols-2"');
  });

  it.each([
    {
      locale: "fa-IR" as const,
      labels: [
        "کدام عوامل بیشترین تأثیر را روی هزینه مواد اولیه غذایی، حقوق، اجاره و عملیات روزانه دارند؟",
        "وقتی هزینه مواد غذایی یا حقوق افزایش پیدا می‌کند، این تغییر معمولاً با چه سرعتی",
        "معمولاً با چه سرعتی قیمت‌های منو را تغییر می‌دهید؟",
        "اگر تعداد سفارش‌ها بیشتر شود",
        "ادامه فعالیت شما چقدر به دسترسی مستمر به مواد اولیه تازه، کارکنان آشپزخانه و تجهیزات وابسته است؟"
      ]
    },
    {
      locale: "en-US" as const,
      labels: [
        "Which factors have the greatest impact on food ingredients, payroll, rent, and daily service costs?",
        "When food-ingredient or payroll costs rise, how quickly",
        "how quickly do you update menu prices?",
        "If the number of orders increases",
        "How dependent is continued operation on reliable access to fresh ingredients, kitchen staff, and equipment?"
      ]
    }
  ])("resolves all five behavior concepts through the relative BehaviorPresentation contract in $locale", ({locale, labels}) => {
    behaviorQuestions.forEach((question, index) => {
      const html = renderQuestion(question, {locale, businessType: "FOOD_AND_BEVERAGE", businessSubtype: "RESTAURANT"});
      expect(html).toContain(labels[index]);
      expect(html).not.toContain("BehaviorPresentation.");
    });
  });

  it("preloads an existing behavior answer in the editor", () => {
    const question = {...capacityQuestion, answer: {value: "MEDIUM", quality: "EXACT" as const, source: "USER_REPORTED", observedAt: "2026-09-24T00:00:00Z"}};
    const html = renderQuestion(question, {locale: "en-US", businessType: "HEALTHCARE", businessSubtype: "CLINIC"});
    expect(html).toContain('aria-pressed="true"');
    expect(html).toMatch(/aria-pressed="true"[\s\S]*?Medium/);
  });

  it("renders only the group-specific offering volume prompt and restores its answer", () => {
    const question: Question = {
      id: "offerings.volume",
      type: "NUMBER",
      labelKey: "question.offerings.volume",
      hintKey: "hint.offerings.volume",
      section: "OFFERINGS",
      importance: "RECOMMENDED",
      options: [],
      allowUnknown: true,
      allowApproximate: true,
      answer: {value: 12000, quality: "EXACT", source: "USER_REPORTED", observedAt: "2026-09-23T00:00:00Z"}
    };
    const html = renderQuestion(question, {businessType: "FOOD_AND_BEVERAGE", businessSubtype: "RESTAURANT", offeringGroupName: "wn"});

    expect(html).toContain("در یک ماه معمولی تقریباً چند سفارش از «wn» دارید؟");
    expect(html).not.toContain("در یک ماه معمولاً چند سفارش یا مشتری را پاسخ می‌دهید؟");
    expect((html.match(/«wn»/g) ?? [])).toHaveLength(1);
    expect(html).toContain('value="12000"');
  });

  it.each([
    {locale: "fa-IR" as const, expected: "یک فروش معمولی از «بیس» تقریباً چقدر است؟"},
    {locale: "en-US" as const, expected: "About how much is a typical sale from “Base”?"}
  ])("does not append an offering-group suffix when the resolved $locale label already contains the name", ({locale, expected}) => {
    const question: Question = {
      id: "offerings.average_price",
      type: "MONEY",
      labelKey: "question.offerings.average_price",
      hintKey: "hint.offerings.average_price",
      section: "OFFERINGS",
      importance: "RECOMMENDED",
      options: [],
      allowUnknown: true,
      allowApproximate: true
    };
    const name = locale === "fa-IR" ? "بیس" : "Base";
    const html = renderQuestion(question, {locale, businessType: "FOOD_AND_BEVERAGE", offeringGroupName: name});

    expect(html).toContain(expected);
    expect(html).not.toContain(`${expected} —`);
    expect(html.split(name)).toHaveLength(2);
  });

  it("preserves offering-group context when the resolved label does not contain the name", () => {
    const question: Question = {
      id: "offerings.direct_cost",
      type: "MONEY",
      labelKey: "question.offerings.direct_cost",
      hintKey: "hint.offerings.direct_cost",
      section: "OFFERINGS",
      importance: "RECOMMENDED",
      options: [],
      allowUnknown: true,
      allowApproximate: true
    };
    const html = renderQuestion(question, {locale: "en-US", businessType: "FOOD_AND_BEVERAGE", offeringGroupName: "group"});

    expect(html).toContain("What is the average direct ingredient and preparation cost for this group? — «group»");
  });

  it.each([
    {
      locale: "fa-IR" as const,
      period: "شهریور ۱۴۰۵",
      activityLabel: "در شهریور ۱۴۰۵ چند مراجعه، نوبت یا درمان انجام دادید؟",
      activityHint: "مجموع همه مراجعات یا خدمات انجام‌شده در این ماه را وارد کنید؛ مراجعه‌های تکراری یک فرد هم جداگانه شمرده می‌شوند.",
      customerLabel: "در شهریور ۱۴۰۵ تقریباً چند بیمار یا مراجع یکتا داشتید؟",
      customerHint: "هر فرد را فقط یک‌بار حساب کنید، حتی اگر در این ماه چند بار مراجعه کرده باشد."
    },
    {
      locale: "en-US" as const,
      period: "September 2026",
      activityLabel: "In September 2026, how many visits, appointments, or treatments did you provide?",
      activityHint: "Enter the total number of visits or services provided this month; repeat visits by the same person count separately.",
      customerLabel: "In September 2026, approximately how many unique patients or visitors did you have?",
      customerHint: "Count each person only once, even if they visited multiple times this month."
    }
  ])("separates healthcare activity from unique patients in $locale", ({locale, period, activityLabel, activityHint, customerLabel, customerHint}) => {
    const base: Question = {type: "NUMBER", section: "MONTHLY", importance: "OPTIONAL", options: [], allowUnknown: true, allowApproximate: true, labelKey: "", hintKey: "", id: ""};
    const activity = {...base, id: "monthly.volume", labelKey: "question.monthly.volume", hintKey: "hint.monthly.volume"};
    const customers = {...base, id: "monthly.customers", labelKey: "question.monthly.customers", hintKey: "hint.monthly.customers"};

    const activityHTML = renderQuestion(activity, {locale, businessType: "HEALTHCARE", businessSubtype: "CLINIC", periodLabel: period});
    const customerHTML = renderQuestion(customers, {locale, businessType: "HEALTHCARE", businessSubtype: "CLINIC", periodLabel: period});

    expect(activityHTML).toContain(activityLabel);
    expect(activityHTML).toContain(activityHint);
    expect(customerHTML).toContain(customerLabel);
    expect(customerHTML).toContain(customerHint);
    expect(activityHTML).not.toContain(customerLabel);
    expect(customerHTML).not.toContain(activityLabel);
  });
});
