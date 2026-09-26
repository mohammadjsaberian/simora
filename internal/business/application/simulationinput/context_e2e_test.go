package simulationinput

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	stateapp "simora/internal/business/application/state"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

type aiFixtureSpec struct {
	name       string
	business   entity.Business
	category   entity.Category
	drivers    []string
	impactLag  string
	repriceLag string
	flex       string
	dependency string
	price      int64
	unitCost   int64
	groupVol   int64
	unit       string
	revenue    int64
	directCost int64
	fixedCost  int64
	volume     int64
	capacity   *int64
	customers  int64
	marketing  *int64
	costBPS    int32
	priceBPS   int32
}

func TestInitialAIRequestFromPersistedBusinessState(t *testing.T) {
	capacity160, capacity180 := int64(160000), int64(180000)
	marketing12 := int64(12000000)
	stage := "ESTABLISHED"
	country := "IR"
	fixtures := []aiFixtureSpec{
		{
			name: "food manufacturing", business: fixtureBusiness(entity.BusinessTypeManufacturing, "FOOD_PRODUCTION", entity.BusinessModelPhysicalProducts, "IRR", &stage, &country),
			category: entity.Category{ID: 11, Name: "Frozen meals"}, drivers: []string{"FOOD_INPUTS", "LABOR", "PACKAGING"}, impactLag: "WEEKS", repriceLag: "UNDER_ONE_MONTH", flex: "MEDIUM", dependency: "HIGH",
			price: 3000000, unitCost: 1800000, groupVol: 125000, unit: "UNITS_PRODUCED", revenue: 390000000, directCost: 240000000, fixedCost: 80000000, volume: 125000, capacity: &capacity160, customers: 70_000, costBPS: 1500, priceBPS: 500,
		},
		{
			name: "healthcare service", business: fixtureBusiness(entity.BusinessTypeHealthcare, "CLINIC", entity.BusinessModelServices, "IRR", &stage, &country),
			category: entity.Category{ID: 21, Name: "Clinic visits"}, drivers: []string{"CLINICAL_STAFF", "MEDICAL_SUPPLIES", "RENT"}, impactLag: "WEEKS", repriceLag: "THREE_TO_SIX_MONTHS", flex: "LOW", dependency: "VERY_HIGH",
			price: 4500000, unitCost: 1200000, groupVol: 125000, unit: "PATIENT_VISITS", revenue: 580000000, directCost: 155000000, fixedCost: 210000000, volume: 125000, capacity: &capacity180, customers: 80_000, costBPS: 1000, priceBPS: 0,
		},
		{
			name: "retail inventory", business: fixtureBusiness(entity.BusinessTypeRetail, "FASHION", entity.BusinessModelPhysicalProducts, "IRR", &stage, &country),
			category: entity.Category{ID: 31, Name: "Everyday clothing"}, drivers: []string{"GOODS_PURCHASE", "EXCHANGE_RATE", "SHIPPING"}, impactLag: "IMMEDIATE", repriceLag: "UNDER_ONE_MONTH", flex: "MEDIUM", dependency: "HIGH",
			price: 7000000, unitCost: 4200000, groupVol: 90000, unit: "TRANSACTIONS", revenue: 650000000, directCost: 390000000, fixedCost: 95000000, volume: 90000, customers: 72_000, marketing: &marketing12, costBPS: 2000, priceBPS: 1200,
		},
	}

	for _, spec := range fixtures {
		t.Run(spec.name, func(t *testing.T) {
			harness := newAIFixtureHarness(spec)
			snapshot, request, encoded := harness.persistAndBuild(t)

			require.Equal(t, spec.business.BusinessType, snapshot.Profile.BusinessType)
			require.Equal(t, string(spec.business.BusinessType), request.Business.Type)
			require.Equal(t, *spec.business.BusinessSubtype, request.Business.Subtype)
			require.Equal(t, string(spec.business.BusinessModel), request.Business.Model)
			require.Equal(t, spec.business.Currency, request.Business.Currency)
			require.Equal(t, int64(1), request.Business.MoneyScale)
			require.NotNil(t, request.Behavior)
			require.Equal(t, spec.drivers, request.Behavior.CostDrivers)
			require.Equal(t, spec.impactLag, request.Behavior.CostImpactLag)
			require.Equal(t, spec.repriceLag, request.Behavior.RepricingLag)
			require.Equal(t, spec.flex, request.Behavior.CapacityFlexibility)
			require.Equal(t, spec.dependency, request.Behavior.CriticalResourceDependency)

			require.Equal(t, spec.revenue, *request.Baseline.Revenue, "the edited monthly value must replace the first value")
			require.Equal(t, spec.directCost, *request.Baseline.TotalDirectCost)
			require.Equal(t, spec.fixedCost, *request.Baseline.FixedCost)
			require.Equal(t, spec.price, *request.Baseline.UnitPrice)
			require.Equal(t, spec.unitCost, *request.Baseline.UnitDirectCost)
			require.Equal(t, float64(spec.volume)/1000, *request.Baseline.Volume)
			require.Equal(t, spec.unit, request.Baseline.VolumeUnit)
			require.Equal(t, float64(spec.customers)/1000, *request.Baseline.Customers)
			if spec.capacity == nil {
				require.Nil(t, request.Baseline.Capacity)
			} else {
				require.Equal(t, float64(*spec.capacity)/1000, *request.Baseline.Capacity)
			}
			if spec.marketing == nil {
				require.Nil(t, request.Baseline.MarketingSpend)
			} else {
				require.Equal(t, *spec.marketing, *request.Baseline.MarketingSpend)
			}
			require.Equal(t, spec.costBPS, *request.Economic.BusinessCostChangeBPS)
			require.Equal(t, spec.priceBPS, *request.Economic.SellingPriceChangeBPS)

			require.Len(t, request.Groups, 1, "stale or duplicate economics must not create duplicate groups")
			require.Equal(t, spec.category.Name, request.Groups[0].Name)
			require.Equal(t, spec.price, *request.Groups[0].AveragePrice)
			require.Equal(t, spec.unitCost, *request.Groups[0].AverageDirectCost)
			require.Equal(t, float64(spec.groupVol)/1000, *request.Groups[0].Volume)
			require.Equal(t, spec.unit, request.Groups[0].VolumeUnit)
			require.NotNil(t, request.Checks)
			require.Equal(t, ComparisonMismatch, request.Checks.RevenueStatus)
			require.Equal(t, ComparisonMismatch, request.Checks.DirectCostStatus)

			payload := string(encoded)
			for _, forbidden := range []string{"observations", "history", "createdAt", "updatedAt", "observedAt", "questionnaire", "label", "hint", `"id"`, "USER_REPORTED", "quality"} {
				require.NotContains(t, payload, forbidden)
			}
			require.Less(t, len(encoded), 1400)
			t.Logf("%s InitialAIRequest (%d bytes): %s", spec.name, len(encoded), payload)

			beforeHistory := append([]byte(nil), encoded...)
			for index := 0; index < 1000; index++ {
				text := "unrelated historical event"
				harness.repository.observations = append(harness.repository.observations, entity.BusinessObservation{ID: uint64(10000 + index), BusinessID: spec.business.ID, Domain: entity.ObservationEvent, Metric: "UNUSUAL_EVENT", Period: "2020-01", TextValue: &text, Quality: entity.QualityExact})
			}
			withHistory, err := harness.service.GetSnapshot(context.Background(), spec.business.TenantID)
			require.NoError(t, err)
			historyPayload, err := json.Marshal(BuildInitialAIRequest(withHistory, "Evaluate a 15% cost increase"))
			require.NoError(t, err)
			require.Equal(t, beforeHistory, historyPayload)
		})
	}
}

func TestHealthcareAIContextKeepsVisitsAndUniquePatientsDistinct(t *testing.T) {
	stage, country, capacity := "ESTABLISHED", "IR", int64(180000)
	spec := aiFixtureSpec{
		name: "healthcare", business: fixtureBusiness(entity.BusinessTypeHealthcare, "CLINIC", entity.BusinessModelServices, "IRR", &stage, &country),
		category: entity.Category{ID: 41, Name: "Visits"}, drivers: []string{"CLINICAL_STAFF", "MEDICAL_SUPPLIES"}, impactLag: "WEEKS", repriceLag: "CONSTRAINED", flex: "LOW", dependency: "VERY_HIGH",
		price: 4000000, unitCost: 1000000, groupVol: 125000, unit: "PATIENT_VISITS", revenue: 500000001, directCost: 130000000, fixedCost: 200000000, volume: 125000, capacity: &capacity, customers: 80000,
	}
	_, request, _ := newAIFixtureHarness(spec).persistAndBuild(t)
	require.Equal(t, 125.0, *request.Baseline.Volume)
	require.Equal(t, "PATIENT_VISITS", request.Baseline.VolumeUnit)
	require.Equal(t, 80.0, *request.Baseline.Customers)
	require.NotEqual(t, *request.Baseline.Volume, *request.Baseline.Customers)
}

func fixtureBusiness(businessType entity.BusinessType, subtype string, model entity.BusinessModel, currency string, stage, country *string) entity.Business {
	return entity.Business{ID: 100, TenantID: 1, Name: "Fixture business", BusinessType: businessType, BusinessSubtype: &subtype, BusinessModel: model,
		Granularity: entity.OfferingGranularityCategory, Country: country, Stage: stage, Currency: currency, Timezone: "UTC", SetupCompleted: true}
}

type aiFixtureHarness struct {
	spec       aiFixtureSpec
	repository *aiFixtureRepository
	business   *aiFixtureBusiness
	catalog    *aiFixtureCatalog
	service    *stateapp.Service
}

func newAIFixtureHarness(spec aiFixtureSpec) *aiFixtureHarness {
	business := &aiFixtureBusiness{value: spec.business}
	catalog := &aiFixtureCatalog{categories: []entity.Category{spec.category}}
	catalog.categories[0].BusinessID = spec.business.ID
	repository := &aiFixtureRepository{sessions: map[string]*entity.QuestionnaireSession{}, answers: map[uint64]map[string]entity.QuestionnaireAnswer{}}
	service := stateapp.New(repository, business, catalog, aiFixtureProducts{})
	return &aiFixtureHarness{spec: spec, repository: repository, business: business, catalog: catalog, service: service}
}

func (h *aiFixtureHarness) persistAndBuild(t *testing.T) (*stateapp.Snapshot, InitialAIRequest, []byte) {
	t.Helper()
	ctx := context.Background()
	onboarding := stateapp.QuestionnaireRequest{TenantID: h.spec.business.TenantID, Mode: entity.QuestionnaireOnboarding}
	h.answer(t, onboarding, "behavior.cost_drivers", h.spec.drivers)
	h.answer(t, onboarding, "behavior.cost_impact_lag", h.spec.impactLag)
	h.answer(t, onboarding, "behavior.repricing_lag", h.spec.repriceLag)
	h.answer(t, onboarding, "behavior.capacity_flexibility", h.spec.flex)
	h.answer(t, onboarding, "behavior.critical_resource_dependency", h.spec.dependency)

	period := time.Now().UTC().Format("2006-01")
	_, err := h.service.UpsertCategoryEconomics(ctx, stateapp.CategoryEconomicsRequest{TenantID: h.spec.business.TenantID, CategoryID: h.spec.category.ID, Period: period,
		AverageSellingPriceMinor: &h.spec.price, AverageDirectCostMinor: &h.spec.unitCost, VolumeMilli: &h.spec.groupVol, VolumeUnit: h.spec.unit,
		Coverage: entity.CoverageFullCategory, Source: entity.SourceUserReported, Quality: entity.QualityExact})
	require.NoError(t, err)

	monthly := stateapp.QuestionnaireRequest{TenantID: h.spec.business.TenantID, Mode: entity.QuestionnaireMonthlyCheckin, Period: period}
	h.answer(t, monthly, "monthly.revenue", h.spec.revenue-1)
	h.answer(t, monthly, "monthly.direct_cost", h.spec.directCost)
	h.answer(t, monthly, "monthly.fixed_cost", h.spec.fixedCost)
	h.answer(t, monthly, "monthly.volume", h.spec.volume)
	h.answer(t, monthly, "monthly.customers", h.spec.customers)
	if h.spec.capacity != nil {
		h.answer(t, monthly, "monthly.capacity", *h.spec.capacity)
	}
	if h.spec.marketing != nil {
		h.answer(t, monthly, "monthly.marketing_spend", *h.spec.marketing)
	}
	h.answer(t, monthly, "monthly.cost_change_rate", h.spec.costBPS)
	h.answer(t, monthly, "monthly.selling_price_change", h.spec.priceBPS)
	h.answer(t, monthly, "monthly.revenue", h.spec.revenue)
	_, err = h.service.CompleteQuestionnaire(ctx, monthly)
	require.NoError(t, err)

	// Inject older same-period rows to verify the AI boundary selects the latest
	// canonical value and never multiplies stale duplicates into totals/groups.
	oldTime := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	staleRevenue := h.spec.revenue - 10
	h.repository.observations = append(h.repository.observations, entity.BusinessObservation{ID: 9001, BusinessID: h.spec.business.ID, Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", Period: period, AmountMinor: &staleRevenue, Source: entity.SourceImported, Quality: entity.QualityExact, UpdatedAt: oldTime, ObservedAt: oldTime})
	stalePrice := h.spec.price / 2
	h.repository.economics = append(h.repository.economics, entity.CategoryEconomics{ID: 9002, BusinessID: h.spec.business.ID, CategoryID: h.spec.category.ID, Period: period, AverageSellingPriceMinor: &stalePrice, AverageDirectCostMinor: &h.spec.unitCost, VolumeMilli: &h.spec.groupVol, VolumeUnit: h.spec.unit, Coverage: entity.CoverageFullCategory, Source: entity.SourceImported, Quality: entity.QualityExact, UpdatedAt: oldTime})
	staleMarketing := int64(999999)
	h.repository.observations = append(h.repository.observations, entity.BusinessObservation{ID: 9003, BusinessID: h.spec.business.ID, Domain: entity.ObservationMarketing, Metric: "MARKETING_SPEND", Period: period, AmountMinor: &staleMarketing, Source: entity.SourceImported, Quality: entity.QualityExact, UpdatedAt: oldTime})

	snapshot, err := h.service.GetSnapshot(ctx, h.spec.business.TenantID)
	require.NoError(t, err)
	request := BuildInitialAIRequest(snapshot, "Evaluate a 15% cost increase")
	encoded, err := json.Marshal(request)
	require.NoError(t, err)
	return snapshot, request, encoded
}

func (h *aiFixtureHarness) answer(t *testing.T, request stateapp.QuestionnaireRequest, questionID string, value any) {
	t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(t, err)
	_, err = h.service.AnswerQuestion(context.Background(), stateapp.AnswerRequest{QuestionnaireRequest: request, QuestionID: questionID, Value: raw, Quality: entity.QualityExact})
	require.NoError(t, err, questionID)
}

type aiFixtureBusiness struct{ value entity.Business }

func (f *aiFixtureBusiness) GetByTenantID(_ context.Context, tenantID uint64) (*entity.Business, error) {
	if f.value.TenantID != tenantID {
		return nil, fixtureNotFound()
	}
	copy := f.value
	return &copy, nil
}
func (f *aiFixtureBusiness) Update(_ context.Context, value *entity.Business) error {
	f.value = *value
	return nil
}

type aiFixtureCatalog struct{ categories []entity.Category }

func (f *aiFixtureCatalog) Create(_ context.Context, value *entity.Category) error {
	if value.ID == 0 {
		value.ID = uint64(len(f.categories) + 1)
	}
	f.categories = append(f.categories, *value)
	return nil
}
func (f *aiFixtureCatalog) GetByID(_ context.Context, businessID, categoryID uint64) (*entity.Category, error) {
	for _, value := range f.categories {
		if value.BusinessID == businessID && value.ID == categoryID {
			copy := value
			return &copy, nil
		}
	}
	return nil, fixtureNotFound()
}
func (f *aiFixtureCatalog) GetByBusinessID(_ context.Context, businessID uint64) ([]entity.Category, error) {
	result := make([]entity.Category, 0)
	for _, value := range f.categories {
		if value.BusinessID == businessID {
			result = append(result, value)
		}
	}
	return result, nil
}

type aiFixtureProducts struct{}

func (aiFixtureProducts) GetByBusinessID(context.Context, uint64) ([]entity.Product, error) {
	return []entity.Product{}, nil
}

type aiFixtureRepository struct {
	sessions     map[string]*entity.QuestionnaireSession
	answers      map[uint64]map[string]entity.QuestionnaireAnswer
	observations []entity.BusinessObservation
	economics    []entity.CategoryEconomics
	nextID       uint64
	clock        int64
}

func (f *aiFixtureRepository) sessionKey(businessID uint64, mode entity.QuestionnaireMode, period string) string {
	return fmt.Sprintf("%d:%s:%s", businessID, mode, period)
}
func (f *aiFixtureRepository) tick() time.Time {
	f.clock++
	return time.Date(2026, 9, 1, 0, 0, int(f.clock), 0, time.UTC)
}
func (f *aiFixtureRepository) GetOrCreateSession(_ context.Context, businessID uint64, mode entity.QuestionnaireMode, period string) (*entity.QuestionnaireSession, error) {
	key := f.sessionKey(businessID, mode, period)
	if f.sessions[key] == nil {
		f.nextID++
		f.sessions[key] = &entity.QuestionnaireSession{ID: f.nextID, BusinessID: businessID, Mode: mode, Period: period, Status: entity.QuestionnaireInProgress}
		f.answers[f.nextID] = map[string]entity.QuestionnaireAnswer{}
	}
	copy := *f.sessions[key]
	return &copy, nil
}
func (f *aiFixtureRepository) GetSession(_ context.Context, businessID uint64, mode entity.QuestionnaireMode, period string) (*entity.QuestionnaireSession, error) {
	value := f.sessions[f.sessionKey(businessID, mode, period)]
	if value == nil {
		return nil, fixtureNotFound()
	}
	copy := *value
	return &copy, nil
}
func (f *aiFixtureRepository) ListSessions(_ context.Context, businessID uint64, mode entity.QuestionnaireMode) ([]entity.QuestionnaireSession, error) {
	result := make([]entity.QuestionnaireSession, 0)
	for _, value := range f.sessions {
		if value.BusinessID == businessID && value.Mode == mode {
			result = append(result, *value)
		}
	}
	return result, nil
}
func (f *aiFixtureRepository) GetAnswers(_ context.Context, sessionID uint64) (map[string]entity.QuestionnaireAnswer, error) {
	result := map[string]entity.QuestionnaireAnswer{}
	for key, value := range f.answers[sessionID] {
		result[key] = value
	}
	return result, nil
}
func (f *aiFixtureRepository) UpsertAnswer(_ context.Context, sessionID uint64, answer entity.QuestionnaireAnswer, current string) error {
	f.answers[sessionID][answer.QuestionID] = answer
	for _, session := range f.sessions {
		if session.ID == sessionID {
			session.CurrentQuestionID = current
		}
	}
	return nil
}
func (f *aiFixtureRepository) CompleteSession(_ context.Context, sessionID uint64) error {
	for _, session := range f.sessions {
		if session.ID == sessionID {
			session.Status = entity.QuestionnaireComplete
		}
	}
	return nil
}
func (f *aiFixtureRepository) UpsertObservation(_ context.Context, value *entity.BusinessObservation) error {
	for index := range f.observations {
		current := &f.observations[index]
		if current.BusinessID == value.BusinessID && current.Domain == value.Domain && current.Metric == value.Metric && current.Period == value.Period && current.Dimension == value.Dimension && fixtureID(current.CategoryID) == fixtureID(value.CategoryID) && fixtureID(current.ProductID) == fixtureID(value.ProductID) {
			value.ID, value.CreatedAt, value.UpdatedAt = current.ID, current.CreatedAt, f.tick()
			f.observations[index] = *value
			return nil
		}
	}
	f.nextID++
	value.ID, value.CreatedAt, value.UpdatedAt = f.nextID, f.tick(), f.tick()
	f.observations = append(f.observations, *value)
	return nil
}
func (f *aiFixtureRepository) ListObservations(_ context.Context, businessID uint64, domain entity.ObservationDomain, period string) ([]entity.BusinessObservation, error) {
	result := make([]entity.BusinessObservation, 0)
	for _, value := range f.observations {
		if value.BusinessID == businessID && (domain == "" || value.Domain == domain) && (period == "" || value.Period == period) {
			result = append(result, value)
		}
	}
	return result, nil
}
func (f *aiFixtureRepository) UpsertCategoryEconomics(_ context.Context, value *entity.CategoryEconomics) error {
	for index := range f.economics {
		current := &f.economics[index]
		if current.BusinessID == value.BusinessID && current.CategoryID == value.CategoryID && current.Period == value.Period {
			value.ID, value.CreatedAt, value.UpdatedAt = current.ID, current.CreatedAt, f.tick()
			f.economics[index] = *value
			return nil
		}
	}
	f.nextID++
	value.ID, value.CreatedAt, value.UpdatedAt = f.nextID, f.tick(), f.tick()
	f.economics = append(f.economics, *value)
	return nil
}
func (f *aiFixtureRepository) ListCategoryEconomics(_ context.Context, businessID uint64, period string) ([]entity.CategoryEconomics, error) {
	result := make([]entity.CategoryEconomics, 0)
	for _, value := range f.economics {
		if value.BusinessID == businessID && (period == "" || value.Period == period) {
			result = append(result, value)
		}
	}
	return result, nil
}

func fixtureID(value *uint64) uint64 {
	if value == nil {
		return 0
	}
	return *value
}

func fixtureNotFound() error {
	return richerror.New("simulationinput.fixture").WithKind(richerror.KindNotFound).WithMessage("not found")
}
