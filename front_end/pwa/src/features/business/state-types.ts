export type DataQuality = "EXACT" | "APPROXIMATE" | "UNKNOWN" | "SKIPPED";
export type QuestionnaireMode = "ONBOARDING" | "MONTHLY_CHECKIN" | "DATA_COMPLETION";
export type QuestionType = "SINGLE_CHOICE" | "MULTI_CHOICE" | "TEXT" | "NUMBER" | "MONEY" | "PERCENTAGE" | "BOOLEAN";
export interface QuestionOption {value: string; labelKey: string}
export interface QuestionAnswer {value: unknown; quality: DataQuality; source: string; observedAt: string}
export interface Question {id: string; type: QuestionType; labelKey: string; hintKey: string; section: string; importance: "REQUIRED" | "RECOMMENDED" | "OPTIONAL"; options: QuestionOption[]; allowUnknown: boolean; allowApproximate: boolean; maxSelections?: number; allowOtherText?: boolean; answer?: QuestionAnswer}
export interface Questionnaire {id: number; mode: QuestionnaireMode; period: string; status: "IN_PROGRESS" | "COMPLETE"; currentQuestionId: string; questions: Question[]; completedCount: number; totalCount: number}

export type ObservationDomain = "REVENUE" | "COST" | "DEMAND" | "CAPACITY" | "CUSTOMER" | "MARKETING" | "PRICING" | "ECONOMIC" | "EVENT";
export interface Observation {id: number; domain: ObservationDomain; metric: string; period: string; categoryId?: number; productId?: number; dimension: string; amountMinor?: number; valueMilli?: number; unit: string; rateBasisPoints?: number; textValue?: string; source: string; quality: DataQuality; observedAt: string; createdAt: string; updatedAt: string}
export interface ObservationInput extends Omit<Observation, "id" | "observedAt" | "createdAt" | "updatedAt"> {observedAt?: string}
export interface CategoryEconomics {id: number; categoryId: number; period: string; averageSellingPriceMinor?: number; averageDirectCostMinor?: number; volumeMilli?: number; volumeUnit: string; revenueMinor?: number; coverage: "FULL_CATEGORY" | "DETAIL_ONLY"; source: string; quality: DataQuality}
export type CategoryEconomicsInput = Omit<CategoryEconomics, "id">;
export interface SnapshotProfile {id: number; name: string; businessType: string; businessSubtype?: string; businessModel: string; granularity: string; country?: string; currency: string; timezone: string; stage?: string; approximateSize?: string; setupCompleted: boolean}
export interface QualitySummary {profileCompleteness: number; financialBaseline: number; costStructure: number; demandData: number; economicContext: number; overallCompleteness: number; dataConfidence: number; simulationReadiness: number; recommendations: string[]}
export interface MonthlySummary {period: string; status: "DUE" | "IN_PROGRESS" | "COMPLETE" | "OVERDUE"; missing: string[]; nextRecommendation: string}
export interface BehaviorProfile {costDrivers: string[]; costDriversOther?: string; costImpactLag: string; repricingLag: string; capacityFlexibility: string; criticalResourceDependency: string}
export interface BusinessSnapshot {profile: SnapshotProfile; behaviorProfile: BehaviorProfile; capabilities: string[]; offeringGroups: Array<{id: number; name: string}>; offerings: Array<{id: number; categoryId: number; name: string; description?: string; unitPrice: number; unitCost: number; status: string}>; categoryEconomics: CategoryEconomics[]; observations: Observation[]; quality: QualitySummary; monthly: MonthlySummary; monthlyHistory: MonthlySummary[]; generatedAt: string; aggregationSemantics: string}
