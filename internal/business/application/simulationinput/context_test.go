package simulationinput

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	stateapp "simora/internal/business/application/state"
	"simora/internal/business/entity"
)

func TestInitialAIRequestContainsBehaviorAndBaselineWithoutRawSnapshotData(t *testing.T) {
	snapshot := completeSnapshot()
	request := BuildInitialAIRequest(snapshot, "What happens if ingredient costs rise 15%?")
	encoded, err := json.Marshal(request)
	require.NoError(t, err)
	payload := string(encoded)
	t.Logf("compact InitialAIRequest: %d bytes: %s", len(encoded), payload)

	require.Contains(t, payload, `"t":"FOOD_AND_BEVERAGE"`)
	require.Contains(t, payload, `"d":["FOOD_INPUTS","LABOR","PACKAGING"]`)
	require.Contains(t, payload, `"cl":"WEEKS"`)
	require.Contains(t, payload, `"rev":900000000`)
	require.Contains(t, payload, `"dc":1800000`)
	require.Contains(t, payload, `"tdc":360000000`)
	require.Contains(t, payload, `"p":3000000`)
	require.Contains(t, payload, `"v":125`)
	require.Contains(t, payload, `"u":"ORDERS"`)
	require.Contains(t, payload, `"cap":175`)
	require.Contains(t, payload, `"cus":80`)
	require.Contains(t, payload, `"costBps":1500`)
	require.Contains(t, payload, `"priceBps":0`)
	require.Contains(t, payload, `"n":"Bread"`)
	require.Contains(t, payload, `"ck":{"r":"MISMATCH","rd":525000000,"c":"MISMATCH","cd":135000000}`)
	require.Contains(t, payload, `"q":"What happens if ingredient costs rise 15%?"`)
	require.NotContains(t, payload, `125000`)

	for _, forbidden := range []string{"observations", "categoryEconomics", "observedAt", "createdAt", "updatedAt", "source", "quality", `"id"`, "USER_REPORTED"} {
		require.NotContains(t, payload, forbidden)
	}
	require.Less(t, len(encoded), 1200)
}

func TestAIContextNormalizesMilliQuantitiesToBusinessUnits(t *testing.T) {
	snapshot := completeSnapshot()
	volume, capacity, customers := int64(125500), int64(175250), int64(80500)
	snapshot.CategoryEconomics[0].VolumeMilli = &volume
	for i := range snapshot.Observations {
		switch snapshot.Observations[i].Metric {
		case "PRACTICAL_CAPACITY":
			snapshot.Observations[i].ValueMilli = &capacity
		case "ACTIVE_CUSTOMERS":
			snapshot.Observations[i].ValueMilli = &customers
		}
	}

	request := BuildInitialAIRequest(snapshot, "scenario")
	require.Equal(t, 125.5, *request.Baseline.Volume)
	require.Equal(t, 175.25, *request.Baseline.Capacity)
	require.Equal(t, 80.5, *request.Baseline.Customers)
	require.Len(t, request.Groups, 1)
	require.Equal(t, 125.5, *request.Groups[0].Volume)

	encoded, err := json.Marshal(request)
	require.NoError(t, err)
	payload := string(encoded)
	require.Contains(t, payload, `"v":125.5`)
	require.Contains(t, payload, `"cap":175.25`)
	require.Contains(t, payload, `"cus":80.5`)
	require.NotContains(t, payload, `125500`)
	require.NotContains(t, payload, `175250`)
	require.NotContains(t, payload, `80500`)
}

func TestAIContextUsesOneExplicitMoneyScale(t *testing.T) {
	request := BuildInitialAIRequest(completeSnapshot(), "scenario")
	require.Equal(t, "IRR", request.Business.Currency)
	require.Equal(t, int64(1), request.Business.MoneyScale)
	require.Equal(t, int64(900000000), *request.Baseline.Revenue)
	require.Equal(t, int64(3000000), *request.Baseline.UnitPrice)
	require.Equal(t, int64(1800000), *request.Baseline.UnitDirectCost)
	require.Equal(t, int64(360000000), *request.Baseline.TotalDirectCost)

	encoded, err := json.Marshal(request)
	require.NoError(t, err)
	payload := string(encoded)
	require.Equal(t, 1, strings.Count(payload, `"IRR"`))
	require.Contains(t, payload, `"c":"IRR","ms":1`)
	require.NotContains(t, strings.ToLower(payload), "minor")
	require.NotContains(t, strings.ToLower(payload), "milli")
}

func TestSimulationContextFlagsInconsistentPriceVolumeRevenueWithoutChangingRevenue(t *testing.T) {
	context := (SimulationContextBuilder{}).Build(completeSnapshot())

	require.Equal(t, int64(900000000), *context.Baseline.RevenueMinor)
	require.Equal(t, int64(3000000), *context.Baseline.EffectivePriceMinor)
	require.Equal(t, int64(125000), *context.Baseline.VolumeMilli)
	require.Equal(t, ComparisonMismatch, context.Consistency.PriceVolumeRevenue.Status)
	require.Equal(t, int64(525000000), *context.Consistency.PriceVolumeRevenue.DifferenceMinor)

	ai := (AIContextBuilder{}).Build(context)
	require.NotNil(t, ai.Checks)
	require.Equal(t, ComparisonMismatch, ai.Checks.RevenueStatus)
	require.Equal(t, int64(525000000), *ai.Checks.RevenueDifference)
}

func TestSimulationContextFlagsInconsistentUnitCostVolumeTotalCostWithoutChangingTotal(t *testing.T) {
	context := (SimulationContextBuilder{}).Build(completeSnapshot())

	require.Equal(t, int64(360000000), *context.Baseline.DirectCostMinor)
	require.Equal(t, int64(1800000), *context.Baseline.EffectiveDirectCostMinor)
	require.Equal(t, int64(125000), *context.Baseline.VolumeMilli)
	require.Equal(t, ComparisonMismatch, context.Consistency.UnitCostVolumeDirectCost.Status)
	require.Equal(t, int64(135000000), *context.Consistency.UnitCostVolumeDirectCost.DifferenceMinor)

	ai := (AIContextBuilder{}).Build(context)
	require.NotNil(t, ai.Checks)
	require.Equal(t, ComparisonMismatch, ai.Checks.DirectCostStatus)
	require.Equal(t, int64(135000000), *ai.Checks.DirectCostDifference)
}

func TestAIContextOmitsUnavailableOptionalValues(t *testing.T) {
	snapshot := &stateapp.Snapshot{Profile: entity.Business{BusinessType: entity.BusinessTypeRetail, BusinessModel: entity.BusinessModelPhysicalProducts, Currency: "IRR", Timezone: "Asia/Tehran"}}
	encoded, err := json.Marshal(BuildInitialAIRequest(snapshot, "test"))
	require.NoError(t, err)
	payload := string(encoded)

	for _, omitted := range []string{`"bh"`, `"e"`, `"g"`, `"cap"`, `"cus"`, `"mk"`, `"rev"`, `"dc"`, `"tdc"`, `"fc"`, `"p"`, `"v"`, `"u"`} {
		require.NotContains(t, payload, omitted)
	}
}

func TestAIContextCarriesMissingSignals(t *testing.T) {
	snapshot := completeSnapshot()
	snapshot.Quality.Recommendations = []string{"ADD_CAPACITY", "ADD_ECONOMIC_CONTEXT"}
	encoded, err := json.Marshal(BuildInitialAIRequest(snapshot, "scenario"))
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"miss":["ADD_CAPACITY","ADD_ECONOMIC_CONTEXT"]`)
}

func TestAIContextSizeDoesNotGrowWithUnrelatedHistory(t *testing.T) {
	base := completeSnapshot()
	baseJSON, err := json.Marshal(BuildInitialAIRequest(base, "scenario"))
	require.NoError(t, err)

	withHistory := completeSnapshot()
	for i := 0; i < 2000; i++ {
		text := strings.Repeat("historical event ", 20)
		withHistory.Observations = append(withHistory.Observations, entity.BusinessObservation{
			ID: uint64(100 + i), Domain: entity.ObservationEvent, Metric: "UNUSUAL_EVENT", Period: "2020-01",
			TextValue: &text, Source: entity.SourceImported, Quality: entity.QualityExact,
			ObservedAt: time.Now(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
		})
	}
	historyJSON, err := json.Marshal(BuildInitialAIRequest(withHistory, "scenario"))
	require.NoError(t, err)
	require.Equal(t, baseJSON, historyJSON)
}

func completeSnapshot() *stateapp.Snapshot {
	subtype, stage := "BAKERY", "ESTABLISHED"
	price, unitCost, volume := int64(3000000), int64(1800000), int64(125000)
	revenue, directCost, fixedCost := int64(900000000), int64(360000000), int64(120000000)
	capacity, customers := int64(175000), int64(80000)
	marketing := int64(15000000)
	costChange, priceChange := int32(1500), int32(0)
	return &stateapp.Snapshot{
		Profile: entity.Business{BusinessType: entity.BusinessTypeFoodAndBeverage, BusinessSubtype: &subtype,
			BusinessModel: entity.BusinessModelPhysicalProducts, Stage: &stage, Currency: "IRR", Timezone: "Asia/Tehran"},
		Behavior: entity.BusinessBehaviorProfile{CostDrivers: []string{"FOOD_INPUTS", "LABOR", "PACKAGING"}, CostImpactLag: "WEEKS",
			RepricingLag: "UNDER_ONE_MONTH", CapacityFlexibility: "MEDIUM", CriticalResourceDependency: "HIGH"},
		Categories: []entity.Category{{ID: 7, Name: "Bread"}},
		CategoryEconomics: []entity.CategoryEconomics{{ID: 99, CategoryID: 7, Period: "2026-09", AverageSellingPriceMinor: &price,
			AverageDirectCostMinor: &unitCost, VolumeMilli: &volume, VolumeUnit: "ORDERS", Coverage: entity.CoverageFullCategory,
			Source: entity.SourceUserReported, Quality: entity.QualityExact, CreatedAt: time.Now(), UpdatedAt: time.Now()}},
		Observations: []entity.BusinessObservation{
			{ID: 1, Domain: entity.ObservationRevenue, Metric: "TOTAL_REVENUE", Period: "2026-09", AmountMinor: &revenue, Source: entity.SourceUserReported, Quality: entity.QualityExact},
			{ID: 2, Domain: entity.ObservationCost, Metric: "DIRECT_COST", Period: "2026-09", AmountMinor: &directCost, Source: entity.SourceUserReported, Quality: entity.QualityExact},
			{ID: 3, Domain: entity.ObservationCost, Metric: "FIXED_COST", Period: "2026-09", AmountMinor: &fixedCost, Source: entity.SourceUserReported, Quality: entity.QualityExact},
			{ID: 4, Domain: entity.ObservationCapacity, Metric: "PRACTICAL_CAPACITY", Period: "2026-09", ValueMilli: &capacity, Unit: "ORDERS", Source: entity.SourceUserReported, Quality: entity.QualityExact},
			{ID: 5, Domain: entity.ObservationCustomer, Metric: "ACTIVE_CUSTOMERS", Period: "2026-09", ValueMilli: &customers, Unit: "CUSTOMERS", Source: entity.SourceUserReported, Quality: entity.QualityExact},
			{ID: 6, Domain: entity.ObservationMarketing, Metric: "MARKETING_SPEND", Period: "2026-09", AmountMinor: &marketing, Source: entity.SourceUserReported, Quality: entity.QualityExact},
			{ID: 7, Domain: entity.ObservationEconomic, Metric: "BUSINESS_COST_INFLATION", Period: "2026-09", RateBasisPoints: &costChange, Source: entity.SourceUserReported, Quality: entity.QualityExact},
			{ID: 8, Domain: entity.ObservationEconomic, Metric: "SELLING_PRICE_CHANGE", Period: "2026-09", RateBasisPoints: &priceChange, Source: entity.SourceUserReported, Quality: entity.QualityExact},
		},
		Quality: stateapp.QualitySummary{Recommendations: []string{}},
	}
}
