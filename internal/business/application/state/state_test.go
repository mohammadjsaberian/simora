package state

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func questionIDs(business *entity.Business, answers map[string]entity.QuestionnaireAnswer, mode entity.QuestionnaireMode) map[string]bool {
	session := &entity.QuestionnaireSession{Mode: mode}
	state := buildQuestionnaireState(business, session, answers)
	result := map[string]bool{}
	for _, item := range state.Questions {
		result[item.Definition.ID] = true
	}
	return result
}

func TestAdaptiveQuestionConditions(t *testing.T) {
	restaurant := &entity.Business{BusinessType: entity.BusinessTypeFoodAndBeverage, BusinessSubtype: ptr("RESTAURANT"), BusinessModel: entity.BusinessModelPhysicalProducts}
	ids := questionIDs(restaurant, nil, entity.QuestionnaireOnboarding)
	require.True(t, ids["cost.raw_material_monthly"])
	require.False(t, ids["cost.inventory_purchase_monthly"])

	fashion := &entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION"), BusinessModel: entity.BusinessModelPhysicalProducts}
	ids = questionIDs(fashion, nil, entity.QuestionnaireOnboarding)
	require.False(t, ids["cost.raw_material_monthly"])
	require.True(t, ids["cost.inventory_purchase_monthly"])

	ids = questionIDs(fashion, nil, entity.QuestionnaireMonthlyCheckin)
	require.True(t, ids["monthly.cost_change_rate"])

	require.False(t, ids["monthly.volume_unit"])
	require.False(t, ids["monthly.capacity_change"])
	require.False(t, questionIDs(fashion, nil, entity.QuestionnaireOnboarding)["economic.general_inflation"])
}

func TestOnboardingDirectCostQuestionsDoNotOverlap(t *testing.T) {
	tests := []struct {
		name         string
		business     *entity.Business
		rawMaterials bool
		consumables  bool
	}{
		{
			name:         "food production keeps raw materials only",
			business:     &entity.Business{BusinessType: entity.BusinessTypeManufacturing, BusinessSubtype: ptr("FOOD_PRODUCTION"), BusinessModel: entity.BusinessModelPhysicalProducts},
			rawMaterials: true,
		},
		{
			name:         "food and beverage does not duplicate direct inputs as consumables",
			business:     &entity.Business{BusinessType: entity.BusinessTypeFoodAndBeverage, BusinessSubtype: ptr("RESTAURANT"), BusinessModel: entity.BusinessModelPhysicalProducts},
			rawMaterials: true,
		},
		{
			name:        "healthcare service consumables remain applicable",
			business:    &entity.Business{BusinessType: entity.BusinessTypeHealthcare, BusinessSubtype: ptr("DENTAL"), BusinessModel: entity.BusinessModelServices},
			consumables: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ids := questionIDs(tt.business, nil, entity.QuestionnaireOnboarding)
			require.Equal(t, tt.rawMaterials, ids["cost.raw_material_monthly"])
			require.Equal(t, tt.consumables, ids["cost.consumables_monthly"])
			require.False(t, ids["cost.raw_material_monthly"] && ids["cost.consumables_monthly"])
		})
	}
}

func TestOnboardingOrderKeepsOfferingGroupLast(t *testing.T) {
	business := &entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION"), BusinessModel: entity.BusinessModelPhysicalProducts}
	definitions := onboardingDefinitions(business)
	require.Equal(t, "profile.type", definitions[0].ID)
	require.Equal(t, "profile.subtype", definitions[1].ID)
	require.Equal(t, "profile.model", definitions[2].ID)
	require.Equal(t, behaviorQuestionIDs, []string{definitions[8].ID, definitions[9].ID, definitions[10].ID, definitions[11].ID, definitions[12].ID})
	require.Equal(t, []string{"offerings.group_name", "offerings.average_price", "offerings.direct_cost", "offerings.volume", "offerings.volume_unit"}, []string{definitions[len(definitions)-5].ID, definitions[len(definitions)-4].ID, definitions[len(definitions)-3].ID, definitions[len(definitions)-2].ID, definitions[len(definitions)-1].ID})
}

func TestEveryCanonicalSubtypeHasBehaviorPresentation(t *testing.T) {
	count := 0
	for _, item := range entity.BusinessTaxonomy() {
		for _, subtype := range item.Subtypes {
			count++
			presentation, ok := behaviorPresentations[behaviorKey{item.Type, subtype}]
			require.Truef(t, ok, "missing behavior presentation for %s/%s", item.Type, subtype)
			require.GreaterOrEqual(t, len(presentation.costDriverOptions), 2, "%s/%s needs subtype-specific cost drivers", item.Type, subtype)
			require.Equal(t, "OTHER", presentation.costDriverOptions[len(presentation.costDriverOptions)-1])
		}
	}
	require.Equal(t, 60, count)
}

func TestBehaviorLocalizationCoversCanonicalTaxonomyAndOptions(t *testing.T) {
	for _, locale := range []string{"en-US", "fa-IR"} {
		path := filepath.Join("..", "..", "..", "..", "front_end", "pwa", "messages", locale+".json")
		contents, err := os.ReadFile(path)
		require.NoError(t, err)
		var messages map[string]any
		require.NoError(t, json.Unmarshal(contents, &messages))
		behaviorCopy := nestedMap(t, messages, "BehaviorPresentation", "terms")
		questionnaire := nestedMap(t, messages, "Questionnaire", "behavior")
		driverCopy := nestedMap(t, questionnaire, "costDriver")
		optionCopy := nestedMap(t, questionnaire, "option")

		for _, item := range entity.BusinessTaxonomy() {
			typeCopy := nestedMap(t, behaviorCopy, string(item.Type))
			for _, subtype := range item.Subtypes {
				terms := nestedMap(t, typeCopy, subtype)
				for _, key := range []string{"costContext", "costChange", "priceTarget", "capacityDemand", "capacityResources", "criticalResources"} {
					require.NotEmptyf(t, terms[key], "missing %s behavior term for %s/%s in %s", key, item.Type, subtype, locale)
				}
				definitions := behaviorDefinitions(&entity.Business{BusinessType: item.Type, BusinessSubtype: ptr(subtype)})
				for _, option := range definitions[0].Options {
					require.NotEmptyf(t, driverCopy[option.Value], "missing cost driver %s in %s", option.Value, locale)
				}
			}
		}
		for _, group := range []string{"costImpactLag", "repricingLag", "capacityFlexibility", "dependency"} {
			require.NotEmpty(t, nestedMap(t, optionCopy, group))
		}
	}
}

func nestedMap(t *testing.T, value map[string]any, keys ...string) map[string]any {
	t.Helper()
	current := value
	for _, key := range keys {
		next, ok := current[key].(map[string]any)
		require.Truef(t, ok, "missing object %s", strings.Join(keys, "."))
		current = next
	}
	return current
}

func TestBehaviorPresentationDiffersWithinRetail(t *testing.T) {
	fashion := behaviorDefinitions(&entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION")})
	gold := behaviorDefinitions(&entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("GOLD_JEWELRY")})
	require.Equal(t, behaviorCostDrivers, fashion[0].ID)
	require.NotEqual(t, fashion[0].Options, gold[0].Options)
	require.Contains(t, optionValues(fashion[0].Options), "GOODS_PURCHASE")
	require.Contains(t, optionValues(gold[0].Options), "PRECIOUS_METALS")
}

func TestSubtypeChangeRefreshesBehaviorQuestions(t *testing.T) {
	business := &entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION")}
	fashion := onboardingDefinitions(business)[8]
	business.BusinessSubtype = ptr("GOLD_JEWELRY")
	gold := onboardingDefinitions(business)[8]
	require.NotEqual(t, fashion.Options, gold.Options)
	require.Equal(t, behaviorCostDrivers, gold.ID)
	stale := behaviorProfileFromAnswers(business, map[string]entity.QuestionnaireAnswer{behaviorCostDrivers: {Value: json.RawMessage(`["GOODS_PURCHASE"]`), Quality: entity.QualityExact}})
	require.Empty(t, stale.CostDrivers)
}

func TestCostDriversMaximumAndOtherTextValidation(t *testing.T) {
	definition := behaviorDefinitions(&entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION")})[0]
	require.True(t, validateQuestionValue(definition, json.RawMessage(`["GOODS_PURCHASE","RENT","OTHER:custom driver"]`)))
	require.False(t, validateQuestionValue(definition, json.RawMessage(`["GOODS_PURCHASE","RENT","LABOR","MARKETING"]`)))
	require.False(t, validateQuestionValue(definition, json.RawMessage(`["NOT_AN_OPTION"]`)))
	profile := behaviorProfileFromAnswers(&entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION")}, map[string]entity.QuestionnaireAnswer{behaviorCostDrivers: {Value: json.RawMessage(`["RENT","OTHER:seasonal permit"]`), Quality: entity.QualityExact}})
	require.Equal(t, []string{"RENT", "OTHER"}, profile.CostDrivers)
	require.Equal(t, "seasonal permit", *profile.CostDriversOther)
}

func optionValues(options []entity.QuestionOption) []string {
	result := make([]string, len(options))
	for i := range options {
		result[i] = options[i].Value
	}
	return result
}

func TestStaleDependentAnswerIsNotCounted(t *testing.T) {
	business := &entity.Business{BusinessType: entity.BusinessTypeRetail}
	answers := map[string]entity.QuestionnaireAnswer{
		"profile.subtype": {Value: json.RawMessage(`"RESTAURANT"`), Quality: entity.QualityExact},
	}
	state := buildQuestionnaireState(business, &entity.QuestionnaireSession{Mode: entity.QuestionnaireOnboarding}, answers)
	for _, question := range state.Questions {
		if question.Definition.ID == "profile.subtype" {
			require.Nil(t, question.Answer)
			return
		}
	}
	t.Fatal("profile.subtype question not found")
}

func TestQuestionValueAndDeterministicQuality(t *testing.T) {
	percentage := entity.QuestionDefinition{Type: entity.QuestionPercentage}
	require.True(t, validateQuestionValue(percentage, json.RawMessage("1800")))
	require.False(t, validateQuestionValue(percentage, json.RawMessage("1000001")))
	require.False(t, validateQuestionValue(entity.QuestionDefinition{Type: entity.QuestionMoney}, json.RawMessage("-1")))

	business := &entity.Business{Name: "B", BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION"), BusinessModel: entity.BusinessModelPhysicalProducts, Country: ptr("IR"), Currency: "IRR", Timezone: "Asia/Tehran", Granularity: entity.OfferingGranularityMixed}
	price, cost, volume, revenue := int64(100), int64(60), int64(1000), int64(10000)
	quality := calculateQuality(business, []entity.CategoryEconomics{{AverageSellingPriceMinor: &price, AverageDirectCostMinor: &cost, VolumeMilli: &volume, VolumeUnit: "UNITS", Coverage: entity.CoverageFullCategory, Quality: entity.QualityApproximate}}, []entity.BusinessObservation{{Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", AmountMinor: &revenue, Quality: entity.QualityExact}})
	require.Equal(t, int32(100), quality.ProfileCompleteness)
	require.Equal(t, int32(100), quality.SimulationReadiness)
	require.Equal(t, int32(82), quality.DataConfidence)
	require.NotContains(t, quality.Recommendations, "ADD_DIRECT_COST")

	unknownRevenue := int64(999)
	quality = calculateQuality(business, nil, []entity.BusinessObservation{{Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", AmountMinor: &unknownRevenue, Quality: entity.QualityUnknown}})
	require.Contains(t, quality.Recommendations, "ADD_MONTHLY_REVENUE")

	zero := int64(0)
	quality = calculateQuality(business, []entity.CategoryEconomics{{AverageSellingPriceMinor: &zero, AverageDirectCostMinor: &zero, VolumeMilli: &zero, VolumeUnit: "UNITS", Quality: entity.QualityExact}}, []entity.BusinessObservation{{Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", AmountMinor: &zero, Quality: entity.QualityExact}})
	require.Contains(t, quality.Recommendations, "ADD_EFFECTIVE_PRICE")
	require.Contains(t, quality.Recommendations, "ADD_DIRECT_COST")
	require.Contains(t, quality.Recommendations, "ADD_DEMAND_VOLUME")
	require.Contains(t, quality.Recommendations, "ADD_MONTHLY_REVENUE")
}

func TestCategoryOnboardingBaselineSurvivesSnapshotAndReadiness(t *testing.T) {
	businesses := &fakeBusiness{values: map[uint64]*entity.Business{1: {
		ID: 10, TenantID: 1, Name: "Bakery", BusinessType: entity.BusinessTypeFoodAndBeverage,
		BusinessSubtype: ptr("BAKERY"), BusinessModel: entity.BusinessModelPhysicalProducts,
		Granularity: entity.OfferingGranularityCategory, Country: ptr("IR"), Currency: "IRR", Timezone: "Asia/Tehran",
	}}}
	catalog := &fakeCatalog{}
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := New(repo, businesses, catalog, fakeProducts{catalog})
	request := QuestionnaireRequest{TenantID: 1, Mode: entity.QuestionnaireOnboarding}
	answers := []struct{ id, value string }{
		{"profile.type", `"FOOD_AND_BEVERAGE"`}, {"profile.subtype", `"BAKERY"`}, {"profile.model", `"PHYSICAL_PRODUCTS"`},
		{"profile.country", `"IR"`}, {"profile.currency", `"IRR"`}, {"profile.timezone", `"Asia/Tehran"`},
		{"financial.monthly_revenue", `900000000`}, {"offerings.group_name", `"Bread"`},
		{"offerings.average_price", `3000000`}, {"offerings.direct_cost", `1800000`},
		{"offerings.volume", `125000`}, {"offerings.volume_unit", `"ORDERS"`},
	}
	for _, answer := range answers {
		_, err := service.AnswerQuestion(context.Background(), AnswerRequest{QuestionnaireRequest: request, QuestionID: answer.id, Value: json.RawMessage(answer.value), Quality: entity.QualityExact})
		require.NoError(t, err, answer.id)
	}
	_, err := service.CompleteQuestionnaire(context.Background(), request)
	require.NoError(t, err)

	snapshot, err := service.GetSnapshot(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, snapshot.CategoryEconomics, 1)
	economics := snapshot.CategoryEconomics[0]
	require.Equal(t, int64(3000000), *economics.AverageSellingPriceMinor)
	require.Equal(t, int64(1800000), *economics.AverageDirectCostMinor)
	require.Equal(t, int64(125000), *economics.VolumeMilli)
	require.Equal(t, "ORDERS", economics.VolumeUnit)
	require.Equal(t, entity.CoverageFullCategory, economics.Coverage)
	require.NotContains(t, snapshot.Quality.Recommendations, "ADD_EFFECTIVE_PRICE")
	require.NotContains(t, snapshot.Quality.Recommendations, "ADD_DEMAND_VOLUME")
	require.Equal(t, int32(100), snapshot.Quality.SimulationReadiness)
}

func TestMonthlyStatusUsesBusinessTimezoneAndOnlyPastIncompleteIsOverdue(t *testing.T) {
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := &Service{repository: repo}
	business := &entity.Business{ID: 10, Timezone: "Asia/Tehran"}
	// 21:00 UTC on March 31 is already April 1 in Tehran.
	now := time.Date(2026, time.March, 31, 21, 0, 0, 0, time.UTC)

	current := service.monthlySummary(context.Background(), business, now)
	require.Equal(t, "2026-04", current.Period)
	require.Equal(t, entity.MonthlyDue, current.Status)

	session, err := repo.GetOrCreateSession(context.Background(), business.ID, entity.QuestionnaireMonthlyCheckin, "2026-04")
	require.NoError(t, err)
	current = service.monthlySummaryForPeriod(context.Background(), business, now, "2026-04")
	require.Equal(t, entity.MonthlyDue, current.Status)
	require.NoError(t, repo.UpsertAnswer(context.Background(), session.ID, entity.QuestionnaireAnswer{QuestionID: "monthly.revenue", Value: json.RawMessage("100"), Quality: entity.QualityExact}, "monthly.revenue"))
	current = service.monthlySummaryForPeriod(context.Background(), business, now, "2026-04")
	require.Equal(t, entity.MonthlyInProgress, current.Status)
	require.NoError(t, repo.CompleteSession(context.Background(), session.ID))
	current = service.monthlySummaryForPeriod(context.Background(), business, now, "2026-04")
	require.Equal(t, entity.MonthlyComplete, current.Status)

	past := service.monthlySummaryForPeriod(context.Background(), business, now, "2026-03")
	require.Equal(t, entity.MonthlyOverdue, past.Status)

	lateCurrent := time.Date(2026, time.September, 23, 12, 0, 0, 0, time.UTC)
	late := service.monthlySummaryForPeriod(context.Background(), business, lateCurrent, "2026-09")
	require.Equal(t, entity.MonthlyDue, late.Status)
}

func TestProjectedEconomicsQualityUsesOnlyPopulatedValues(t *testing.T) {
	exact := int64(6000)
	approximate := int64(12000)

	quality := projectedEconomicsQuality(
		projectedEconomicValue{quality: entity.QualityUnknown},
		projectedEconomicValue{value: &exact, quality: entity.QualityExact},
	)
	require.Equal(t, entity.QualityExact, quality)

	quality = projectedEconomicsQuality(
		projectedEconomicValue{value: &exact, quality: entity.QualityExact},
		projectedEconomicValue{value: &approximate, quality: entity.QualityApproximate},
	)
	require.Equal(t, entity.QualityApproximate, quality)
	require.Equal(t, entity.QualityUnknown, projectedEconomicsQuality())
}

func TestProjectionKeepsCostDriverOutOfUnit(t *testing.T) {
	repo := &fakeStateRepo{}
	service := &Service{repository: repo}
	answer := entity.QuestionnaireAnswer{Value: json.RawMessage("5000"), Quality: entity.QualityExact}

	err := service.projectAnswers(context.Background(), &entity.Business{ID: 10}, entity.QuestionnaireSession{
		Mode: entity.QuestionnaireDataCompletion, Period: "2026-09",
	}, map[string]entity.QuestionnaireAnswer{"cost.raw_material_monthly": answer})

	require.NoError(t, err)
	require.Len(t, repo.observations, 1)
	require.Equal(t, "RAW_MATERIALS", repo.observations[0].Dimension)
	require.Empty(t, repo.observations[0].Unit)
}

type fakeBusiness struct{ values map[uint64]*entity.Business }

func (f *fakeBusiness) GetByTenantID(_ context.Context, id uint64) (*entity.Business, error) {
	value := f.values[id]
	if value == nil {
		return nil, richerror.New("fake").WithKind(richerror.KindNotFound).WithMessage("not found")
	}
	copy := *value
	return &copy, nil
}
func (f *fakeBusiness) Update(_ context.Context, value *entity.Business) error {
	copy := *value
	f.values[value.TenantID] = &copy
	return nil
}

type fakeCatalog struct {
	categories []entity.Category
	products   []entity.Product
}

func (f *fakeCatalog) Create(_ context.Context, value *entity.Category) error {
	value.ID = uint64(len(f.categories) + 1)
	f.categories = append(f.categories, *value)
	return nil
}
func (f *fakeCatalog) GetByID(_ context.Context, businessID, id uint64) (*entity.Category, error) {
	for _, value := range f.categories {
		if value.BusinessID == businessID && value.ID == id {
			copy := value
			return &copy, nil
		}
	}
	return nil, richerror.New("fake").WithKind(richerror.KindNotFound).WithMessage("not found")
}
func (f *fakeCatalog) GetByBusinessID(_ context.Context, businessID uint64) ([]entity.Category, error) {
	result := []entity.Category{}
	for _, value := range f.categories {
		if value.BusinessID == businessID {
			result = append(result, value)
		}
	}
	return result, nil
}
func (f *fakeCatalog) GetProducts(_ context.Context, businessID uint64) ([]entity.Product, error) {
	result := []entity.Product{}
	for _, value := range f.products {
		if value.BusinessID == businessID {
			result = append(result, value)
		}
	}
	return result, nil
}

type fakeProducts struct{ catalog *fakeCatalog }

func (f fakeProducts) GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Product, error) {
	return f.catalog.GetProducts(ctx, businessID)
}

type fakeStateRepo struct {
	sessions     map[string]*entity.QuestionnaireSession
	answers      map[uint64]map[string]entity.QuestionnaireAnswer
	observations []entity.BusinessObservation
	economics    []entity.CategoryEconomics
	next         uint64
}

func (f *fakeStateRepo) key(id uint64, mode entity.QuestionnaireMode, period string) string {
	return string(rune(id)) + string(mode) + period
}
func (f *fakeStateRepo) GetOrCreateSession(_ context.Context, businessID uint64, mode entity.QuestionnaireMode, period string) (*entity.QuestionnaireSession, error) {
	key := f.key(businessID, mode, period)
	if f.sessions[key] == nil {
		f.next++
		f.sessions[key] = &entity.QuestionnaireSession{ID: f.next, BusinessID: businessID, Mode: mode, Period: period, Status: entity.QuestionnaireInProgress}
		f.answers[f.next] = map[string]entity.QuestionnaireAnswer{}
	}
	copy := *f.sessions[key]
	return &copy, nil
}
func (f *fakeStateRepo) GetSession(_ context.Context, businessID uint64, mode entity.QuestionnaireMode, period string) (*entity.QuestionnaireSession, error) {
	value := f.sessions[f.key(businessID, mode, period)]
	if value == nil {
		return nil, richerror.New("fake").WithKind(richerror.KindNotFound).WithMessage("not found")
	}
	copy := *value
	return &copy, nil
}
func (f *fakeStateRepo) ListSessions(_ context.Context, businessID uint64, mode entity.QuestionnaireMode) ([]entity.QuestionnaireSession, error) {
	result := make([]entity.QuestionnaireSession, 0)
	for _, session := range f.sessions {
		if session.BusinessID == businessID && session.Mode == mode {
			result = append(result, *session)
		}
	}
	return result, nil
}
func (f *fakeStateRepo) GetAnswers(_ context.Context, sessionID uint64) (map[string]entity.QuestionnaireAnswer, error) {
	result := map[string]entity.QuestionnaireAnswer{}
	for key, value := range f.answers[sessionID] {
		result[key] = value
	}
	return result, nil
}
func (f *fakeStateRepo) UpsertAnswer(_ context.Context, sessionID uint64, answer entity.QuestionnaireAnswer, current string) error {
	f.answers[sessionID][answer.QuestionID] = answer
	for _, session := range f.sessions {
		if session.ID == sessionID {
			session.CurrentQuestionID = current
			if session.Status != entity.QuestionnaireComplete {
				session.Status = entity.QuestionnaireInProgress
			}
		}
	}
	return nil
}

func TestBehaviorAnswersPersistAndAppearInSnapshotButNotMonthly(t *testing.T) {
	businesses := &fakeBusiness{values: map[uint64]*entity.Business{1: {ID: 10, TenantID: 1, Name: "Gold", BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("GOLD_JEWELRY"), BusinessModel: entity.BusinessModelPhysicalProducts, Currency: "IRR", Timezone: "Asia/Tehran"}}}
	catalog := &fakeCatalog{}
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := New(repo, businesses, catalog, fakeProducts{catalog})
	ctx := context.Background()
	request := QuestionnaireRequest{TenantID: 1, Mode: entity.QuestionnaireOnboarding}
	answers := map[string]string{
		behaviorCostDrivers:   `["PRECIOUS_METALS","EXCHANGE_RATE","OTHER:security"]`,
		behaviorCostImpactLag: `"IMMEDIATE"`, behaviorRepricingLag: `"IMMEDIATE"`,
		behaviorCapacityFlexibility: `"LOW"`, behaviorCriticalResourceDependency: `"VERY_HIGH"`,
	}
	for id, raw := range answers {
		_, err := service.AnswerQuestion(ctx, AnswerRequest{QuestionnaireRequest: request, QuestionID: id, Value: json.RawMessage(raw), Quality: entity.QualityExact})
		require.NoError(t, err)
	}
	session, err := repo.GetSession(ctx, 10, entity.QuestionnaireOnboarding, "INITIAL")
	require.NoError(t, err)
	require.Len(t, repo.answers[session.ID], 5)

	snapshot, err := service.GetSnapshot(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, []string{"PRECIOUS_METALS", "EXCHANGE_RATE", "OTHER"}, snapshot.Behavior.CostDrivers)
	require.Equal(t, "security", *snapshot.Behavior.CostDriversOther)
	require.Equal(t, "IMMEDIATE", snapshot.Behavior.RepricingLag)
	require.Equal(t, "VERY_HIGH", snapshot.Behavior.CriticalResourceDependency)

	monthly := questionIDs(businesses.values[1], nil, entity.QuestionnaireMonthlyCheckin)
	for _, id := range behaviorQuestionIDs {
		require.False(t, monthly[id])
	}
}
func (f *fakeStateRepo) CompleteSession(_ context.Context, sessionID uint64) error {
	for _, session := range f.sessions {
		if session.ID == sessionID {
			session.Status = entity.QuestionnaireComplete
		}
	}
	return nil
}
func (f *fakeStateRepo) UpsertObservation(_ context.Context, value *entity.BusinessObservation) error {
	for index := range f.observations {
		current := &f.observations[index]
		if current.BusinessID == value.BusinessID && current.Domain == value.Domain && current.Metric == value.Metric && current.Period == value.Period &&
			pointerValue(current.CategoryID) == pointerValue(value.CategoryID) && pointerValue(current.ProductID) == pointerValue(value.ProductID) && current.Dimension == value.Dimension {
			value.ID = current.ID
			f.observations[index] = *value
			return nil
		}
	}
	value.ID = uint64(len(f.observations) + 1)
	f.observations = append(f.observations, *value)
	return nil
}
func (f *fakeStateRepo) ListObservations(_ context.Context, businessID uint64, domain entity.ObservationDomain, _ string) ([]entity.BusinessObservation, error) {
	result := []entity.BusinessObservation{}
	for _, value := range f.observations {
		if value.BusinessID == businessID && (domain == "" || value.Domain == domain) {
			result = append(result, value)
		}
	}
	return result, nil
}
func (f *fakeStateRepo) UpsertCategoryEconomics(_ context.Context, value *entity.CategoryEconomics) error {
	value.ID = uint64(len(f.economics) + 1)
	f.economics = append(f.economics, *value)
	return nil
}
func (f *fakeStateRepo) ListCategoryEconomics(_ context.Context, businessID uint64, _ string) ([]entity.CategoryEconomics, error) {
	result := []entity.CategoryEconomics{}
	for _, value := range f.economics {
		if value.BusinessID == businessID {
			result = append(result, value)
		}
	}
	return result, nil
}

func pointerValue(value *uint64) uint64 {
	if value == nil {
		return 0
	}
	return *value
}

func TestOnboardingResumeCompletionAndTenantIsolation(t *testing.T) {
	businesses := &fakeBusiness{values: map[uint64]*entity.Business{1: {ID: 10, TenantID: 1, Name: "Draft", BusinessType: entity.BusinessTypeOther, Granularity: entity.OfferingGranularityCategory, Currency: "IRR", Timezone: "Asia/Tehran"}, 2: {ID: 20, TenantID: 2, Name: "Other", BusinessType: entity.BusinessTypeOther, Granularity: entity.OfferingGranularityCategory, Currency: "IRR", Timezone: "Asia/Tehran"}}}
	catalog := &fakeCatalog{}
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := New(repo, businesses, catalog, fakeProducts{catalog})
	ctx := context.Background()
	base := QuestionnaireRequest{TenantID: 1, Mode: entity.QuestionnaireOnboarding}
	state, err := service.GetQuestionnaire(ctx, base)
	require.NoError(t, err)
	require.NotEmpty(t, state.Questions)
	answer := func(id, raw string) {
		_, err := service.AnswerQuestion(ctx, AnswerRequest{QuestionnaireRequest: base, QuestionID: id, Value: json.RawMessage(raw), Quality: entity.QualityExact})
		require.NoError(t, err)
	}
	answer("profile.type", `"RETAIL"`)
	_, err = service.AnswerQuestion(ctx, AnswerRequest{QuestionnaireRequest: base, QuestionID: "profile.subtype", Value: json.RawMessage(`"RESTAURANT"`), Quality: entity.QualityExact})
	require.True(t, richerror.IsInvalid(err))
	answer("profile.subtype", `"FASHION"`)
	answer("profile.model", `"PHYSICAL_PRODUCTS"`)
	answer("profile.country", `"IR"`)
	answer("profile.currency", `"IRR"`)
	answer("profile.timezone", `"Asia/Tehran"`)
	answer("offerings.group_name", `"Clothing"`)
	resumed, err := service.GetQuestionnaire(ctx, base)
	require.NoError(t, err)
	require.GreaterOrEqual(t, resumed.CompletedCount, 7)
	completed, err := service.CompleteQuestionnaire(ctx, base)
	require.NoError(t, err)
	require.Equal(t, entity.QuestionnaireComplete, completed.Session.Status)
	require.True(t, businesses.values[1].SetupCompleted)
	require.Len(t, repo.economics, 1)
	require.Equal(t, entity.CoverageFullCategory, repo.economics[0].Coverage)
	other, err := service.GetSnapshot(ctx, 2)
	require.NoError(t, err)
	require.Empty(t, other.CategoryEconomics)
	require.Empty(t, other.Observations)
	_, err = service.UpsertObservation(ctx, ObservationRequest{TenantID: 1, Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", Period: "2026-09", AmountMinor: int64ptr(100), Quality: entity.QualityExact})
	require.NoError(t, err)
	other, err = service.GetSnapshot(ctx, 2)
	require.NoError(t, err)
	require.Empty(t, other.Observations)
}

func TestObservationValueKindsAndCategoryEconomicsValidation(t *testing.T) {
	businesses := &fakeBusiness{values: map[uint64]*entity.Business{1: {ID: 10, TenantID: 1, Name: "Business", BusinessType: entity.BusinessTypeRetail, Currency: "USD", Timezone: "UTC"}}}
	catalog := &fakeCatalog{categories: []entity.Category{{ID: 1, BusinessID: 10, Name: "Main"}}}
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := New(repo, businesses, catalog, fakeProducts{catalog})
	ctx := context.Background()

	_, err := service.UpsertObservation(ctx, ObservationRequest{TenantID: 1, Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", Period: "2026-09", ValueMilli: int64ptr(1000), Quality: entity.QualityExact})
	require.True(t, richerror.IsInvalid(err))
	_, err = service.UpsertObservation(ctx, ObservationRequest{TenantID: 1, Domain: entity.ObservationDemand, Metric: "ACTUAL_VOLUME", Period: "2026-09", ValueMilli: int64ptr(1000), Quality: entity.QualityExact})
	require.True(t, richerror.IsInvalid(err))
	rate := int32(1200)
	_, err = service.UpsertObservation(ctx, ObservationRequest{TenantID: 1, Domain: entity.ObservationEconomic, Metric: "COST_DRIVER_INFLATION", Period: "2026-09", RateBasisPoints: &rate, Quality: entity.QualityExact})
	require.True(t, richerror.IsInvalid(err))
	_, err = service.UpsertCategoryEconomics(ctx, CategoryEconomicsRequest{TenantID: 1, CategoryID: 1, Period: "2026-09", Quality: entity.QualityExact})
	require.True(t, richerror.IsInvalid(err))
}

func TestMonthlyCheckinRequiresCoreAnswersAndAllowsUnknownRevenue(t *testing.T) {
	businesses := &fakeBusiness{values: map[uint64]*entity.Business{1: {ID: 10, TenantID: 1, Name: "Business", BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION"), BusinessModel: entity.BusinessModelPhysicalProducts, Currency: "USD", Timezone: "UTC"}}}
	catalog := &fakeCatalog{}
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := New(repo, businesses, catalog, fakeProducts{catalog})
	ctx := context.Background()
	request := QuestionnaireRequest{TenantID: 1, Mode: entity.QuestionnaireMonthlyCheckin, Period: "2026-09"}

	_, err := service.CompleteQuestionnaire(ctx, request)
	require.True(t, richerror.IsInvalid(err))
	_, err = service.AnswerQuestion(ctx, AnswerRequest{QuestionnaireRequest: request, QuestionID: "monthly.revenue", Value: json.RawMessage("null"), Quality: entity.QualityUnknown})
	require.NoError(t, err)
	completed, err := service.CompleteQuestionnaire(ctx, request)
	require.NoError(t, err)
	require.Equal(t, entity.QuestionnaireComplete, completed.Session.Status)
}

func TestMonthlyUpdateWritesCanonicalObservationsAndEditsPeriodInPlace(t *testing.T) {
	businesses := &fakeBusiness{values: map[uint64]*entity.Business{1: {
		ID: 10, TenantID: 1, Name: "Restaurant", BusinessType: entity.BusinessTypeFoodAndBeverage,
		BusinessSubtype: ptr("RESTAURANT"), BusinessModel: entity.BusinessModelPhysicalProducts,
		Currency: "IRR", Timezone: "UTC",
	}}}
	catalog := &fakeCatalog{}
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := New(repo, businesses, catalog, fakeProducts{catalog})
	ctx := context.Background()
	period := time.Now().UTC().Format("2006-01")
	request := QuestionnaireRequest{TenantID: 1, Mode: entity.QuestionnaireMonthlyCheckin, Period: period}
	answers := []struct{ id, value string }{
		{"monthly.revenue", `900000000`},
		{"monthly.direct_cost", `360000000`},
		{"monthly.fixed_cost", `120000000`},
		{"monthly.volume", `125000`},
		{"monthly.customers", `80000`},
		{"monthly.capacity", `175000`},
		{"monthly.marketing_spend", `15000000`},
		{"monthly.cost_change_rate", `1500`},
		{"monthly.selling_price_change", `500`},
		{"monthly.unusual_event", `"supplier change"`},
	}
	for _, answer := range answers {
		_, err := service.AnswerQuestion(ctx, AnswerRequest{QuestionnaireRequest: request, QuestionID: answer.id, Value: json.RawMessage(answer.value), Quality: entity.QualityExact})
		require.NoError(t, err, answer.id)
	}
	_, err := service.CompleteQuestionnaire(ctx, request)
	require.NoError(t, err)
	require.Len(t, repo.observations, len(answers))

	snapshot, err := service.GetSnapshot(ctx, 1)
	require.NoError(t, err)
	require.Len(t, snapshot.Observations, len(answers))
	require.Equal(t, entity.MonthlyComplete, snapshot.Monthly.Status)
	require.NotEmpty(t, snapshot.MonthlyHistory)
	require.Equal(t, entity.MonthlyComplete, snapshot.MonthlyHistory[0].Status)
	revenue := observationByMetric(t, snapshot.Observations, "TOTAL_REVENUE")
	require.Equal(t, int64(900000000), *revenue.AmountMinor)
	require.Equal(t, int64(175000), *observationByMetric(t, snapshot.Observations, "PRACTICAL_CAPACITY").ValueMilli)

	loaded, err := service.GetQuestionnaire(ctx, request)
	require.NoError(t, err)
	loadedRevenue := questionByID(t, loaded.Questions, "monthly.revenue")
	require.JSONEq(t, `900000000`, string(loadedRevenue.Answer.Value))

	_, err = service.AnswerQuestion(ctx, AnswerRequest{QuestionnaireRequest: request, QuestionID: "monthly.revenue", Value: json.RawMessage(`975000000`), Quality: entity.QualityExact})
	require.NoError(t, err)
	require.Len(t, repo.observations, len(answers))
	snapshot, err = service.GetSnapshot(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, int64(975000000), *observationByMetric(t, snapshot.Observations, "TOTAL_REVENUE").AmountMinor)
}

func observationByMetric(t *testing.T, observations []entity.BusinessObservation, metric string) entity.BusinessObservation {
	t.Helper()
	for _, observation := range observations {
		if observation.Metric == metric {
			return observation
		}
	}
	t.Fatalf("observation %s not found", metric)
	return entity.BusinessObservation{}
}

func questionByID(t *testing.T, questions []QuestionState, id string) QuestionState {
	t.Helper()
	for _, question := range questions {
		if question.Definition.ID == id {
			return question
		}
	}
	t.Fatalf("question %s not found", id)
	return QuestionState{}
}

func TestObservedPeriodsRejectFutureAndAllowCurrentAndPast(t *testing.T) {
	businesses := &fakeBusiness{values: map[uint64]*entity.Business{1: {ID: 10, TenantID: 1, Name: "Business", BusinessType: entity.BusinessTypeRetail, BusinessSubtype: ptr("FASHION"), BusinessModel: entity.BusinessModelPhysicalProducts, Currency: "USD", Timezone: "UTC"}}}
	catalog := &fakeCatalog{categories: []entity.Category{{ID: 1, BusinessID: 10, Name: "Main"}}}
	repo := &fakeStateRepo{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := New(repo, businesses, catalog, fakeProducts{catalog})
	ctx := context.Background()
	now := time.Now().UTC()
	current := now.Format("2006-01")
	past := now.AddDate(0, -1, 0).Format("2006-01")
	future := now.AddDate(0, 1, 0).Format("2006-01")
	futureYear := fmt.Sprintf("%04d-01", now.Year()+1)

	for _, period := range []string{past, current} {
		_, err := service.UpsertObservation(ctx, ObservationRequest{TenantID: 1, Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", Period: period, AmountMinor: int64ptr(100), Quality: entity.QualityExact})
		require.NoError(t, err)
	}
	for _, period := range []string{future, futureYear} {
		_, err := service.UpsertObservation(ctx, ObservationRequest{TenantID: 1, Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", Period: period, AmountMinor: int64ptr(100), Quality: entity.QualityExact})
		require.True(t, richerror.IsInvalid(err))
	}
	_, err := service.UpsertCategoryEconomics(ctx, CategoryEconomicsRequest{TenantID: 1, CategoryID: 1, Period: future, AverageSellingPriceMinor: int64ptr(100), Quality: entity.QualityExact})
	require.True(t, richerror.IsInvalid(err))
	_, err = service.GetQuestionnaire(ctx, QuestionnaireRequest{TenantID: 1, Mode: entity.QuestionnaireMonthlyCheckin, Period: future})
	require.True(t, richerror.IsInvalid(err))
}

func ptr(value string) *string    { return &value }
func int64ptr(value int64) *int64 { return &value }
