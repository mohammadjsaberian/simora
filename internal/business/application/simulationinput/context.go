package simulationinput

import (
	"math/big"
	"sort"
	"strings"

	stateapp "simora/internal/business/application/state"
	"simora/internal/business/entity"
)

// SimulationContext is the precise, history-free input boundary for a future
// deterministic simulation engine. It intentionally contains no persistence
// identifiers, timestamps, sources, or raw observations.
type SimulationContext struct {
	Business       BusinessContext
	Behavior       entity.BusinessBehaviorProfile
	Baseline       CurrentBaseline
	Economic       EconomicSignals
	OfferingGroups []OfferingGroupEconomics
	Consistency    BaselineConsistency
	MissingSignals []string
}

type BusinessContext struct {
	Type     entity.BusinessType
	Subtype  string
	Model    entity.BusinessModel
	Stage    string
	Currency string
	Timezone string
}

type CurrentBaseline struct {
	RevenueMinor             *int64
	DirectCostMinor          *int64
	FixedCostMinor           *int64
	EffectivePriceMinor      *int64
	EffectiveDirectCostMinor *int64
	VolumeMilli              *int64
	VolumeUnit               string
	CapacityMilli            *int64
	CustomersMilli           *int64
	MarketingSpendMinor      *int64
}

type EconomicSignals struct {
	BusinessCostChangeBPS *int32
	SellingPriceChangeBPS *int32
}

type ComparisonStatus string

const (
	ComparisonMatch    ComparisonStatus = "MATCH"
	ComparisonMismatch ComparisonStatus = "MISMATCH"
)

// BaselineConsistency compares independently recorded totals with values
// implied by the per-unit baseline. Recorded RevenueMinor and DirectCostMinor
// remain authoritative; these checks never replace either value.
type BaselineConsistency struct {
	PriceVolumeRevenue       ValueComparison
	UnitCostVolumeDirectCost ValueComparison
}

type ValueComparison struct {
	Status          ComparisonStatus
	DifferenceMinor *int64
}

type OfferingGroupEconomics struct {
	Name                   string
	Period                 string
	AveragePriceMinor      *int64
	AverageDirectCostMinor *int64
	VolumeMilli            *int64
	VolumeUnit             string
	RevenueMinor           *int64
	Coverage               entity.AggregateCoverage
}

type SimulationContextBuilder struct{}

func (SimulationContextBuilder) Build(snapshot *stateapp.Snapshot) SimulationContext {
	if snapshot == nil {
		return SimulationContext{OfferingGroups: []OfferingGroupEconomics{}, MissingSignals: []string{}}
	}
	context := SimulationContext{
		Business: BusinessContext{Type: snapshot.Profile.BusinessType, Subtype: stringValue(snapshot.Profile.BusinessSubtype),
			Model: snapshot.Profile.BusinessModel, Stage: stringValue(snapshot.Profile.Stage), Currency: snapshot.Profile.Currency, Timezone: snapshot.Profile.Timezone},
		Behavior:       snapshot.Behavior,
		OfferingGroups: currentOfferingGroups(snapshot),
		MissingSignals: append([]string{}, snapshot.Quality.Recommendations...),
	}
	context.Baseline.RevenueMinor = latestMoney(snapshot.Observations, entity.ObservationRevenue, "TOTAL_REVENUE")
	context.Baseline.DirectCostMinor = latestMoney(snapshot.Observations, entity.ObservationCost, "DIRECT_COST")
	context.Baseline.FixedCostMinor = latestMoney(snapshot.Observations, entity.ObservationCost, "FIXED_COST")
	capabilities := snapshot.Capabilities
	if len(capabilities) == 0 {
		capabilities = entity.ResolveCapabilities(snapshot.Profile.BusinessType, stringValue(snapshot.Profile.BusinessSubtype), snapshot.Profile.BusinessModel)
	}
	if containsCapability(capabilities, entity.CapabilityCapacityBased) {
		context.Baseline.CapacityMilli, _ = latestQuantity(snapshot.Observations, entity.ObservationCapacity, "PRACTICAL_CAPACITY")
	}
	if customerMetricApplicable(capabilities) {
		context.Baseline.CustomersMilli, _ = latestQuantity(snapshot.Observations, entity.ObservationCustomer, "ACTIVE_CUSTOMERS")
	}
	if containsCapability(capabilities, entity.CapabilityMarketingDependent) {
		context.Baseline.MarketingSpendMinor = latestMoney(snapshot.Observations, entity.ObservationMarketing, "MARKETING_SPEND")
	}
	context.Economic.BusinessCostChangeBPS = latestRate(snapshot.Observations, "BUSINESS_COST_INFLATION")
	context.Economic.SellingPriceChangeBPS = latestRate(snapshot.Observations, "SELLING_PRICE_CHANGE")

	price, directCost, volume, unit := aggregateFullCategoryEconomics(context.OfferingGroups)
	context.Baseline.EffectivePriceMinor = price
	context.Baseline.EffectiveDirectCostMinor = directCost
	context.Baseline.VolumeMilli, context.Baseline.VolumeUnit = latestQuantity(snapshot.Observations, entity.ObservationDemand, "ACTUAL_VOLUME")
	if context.Baseline.VolumeMilli == nil {
		context.Baseline.VolumeMilli, context.Baseline.VolumeUnit = volume, unit
	}
	context.Consistency = baselineConsistency(context.Baseline)
	return context
}

func baselineConsistency(baseline CurrentBaseline) BaselineConsistency {
	return BaselineConsistency{
		PriceVolumeRevenue:       compareRecordedTotal(baseline.RevenueMinor, baseline.EffectivePriceMinor, baseline.VolumeMilli),
		UnitCostVolumeDirectCost: compareRecordedTotal(baseline.DirectCostMinor, baseline.EffectiveDirectCostMinor, baseline.VolumeMilli),
	}
}

// compareRecordedTotal checks recordedTotal against perUnit*volume without
// converting or overwriting either authoritative input. DifferenceMinor is
// recorded minus implied and is omitted if the implied result has a fractional
// canonical money unit.
func compareRecordedTotal(recordedTotal, perUnit, volumeMilli *int64) ValueComparison {
	if recordedTotal == nil || perUnit == nil || volumeMilli == nil {
		return ValueComparison{}
	}
	const quantityScale = int64(1000)
	recordedScaled := new(big.Int).Mul(big.NewInt(*recordedTotal), big.NewInt(quantityScale))
	impliedScaled := new(big.Int).Mul(big.NewInt(*perUnit), big.NewInt(*volumeMilli))
	differenceScaled := new(big.Int).Sub(recordedScaled, impliedScaled)
	if differenceScaled.Sign() == 0 {
		zero := int64(0)
		return ValueComparison{Status: ComparisonMatch, DifferenceMinor: &zero}
	}

	comparison := ValueComparison{Status: ComparisonMismatch}
	difference, remainder := new(big.Int), new(big.Int)
	difference.QuoRem(differenceScaled, big.NewInt(quantityScale), remainder)
	if remainder.Sign() == 0 && difference.IsInt64() {
		value := difference.Int64()
		comparison.DifferenceMinor = &value
	}
	return comparison
}

func currentOfferingGroups(snapshot *stateapp.Snapshot) []OfferingGroupEconomics {
	names := make(map[uint64]string, len(snapshot.Categories))
	for _, category := range snapshot.Categories {
		names[category.ID] = category.Name
	}
	latest := make(map[uint64]entity.CategoryEconomics)
	for _, economics := range snapshot.CategoryEconomics {
		if !usableQuality(economics.Quality) || !hasPositiveEconomics(economics) {
			continue
		}
		if current, ok := latest[economics.CategoryID]; !ok || categoryEconomicsNewer(economics, current) {
			latest[economics.CategoryID] = economics
		}
	}
	categoryIDs := make([]uint64, 0, len(latest))
	for categoryID := range latest {
		categoryIDs = append(categoryIDs, categoryID)
	}
	sort.Slice(categoryIDs, func(i, j int) bool { return categoryIDs[i] < categoryIDs[j] })
	result := make([]OfferingGroupEconomics, 0, len(categoryIDs))
	for _, categoryID := range categoryIDs {
		value := latest[categoryID]
		volume := positiveCopy(value.VolumeMilli)
		unit := ""
		if volume != nil {
			unit = value.VolumeUnit
		}
		result = append(result, OfferingGroupEconomics{Name: names[categoryID], Period: value.Period,
			AveragePriceMinor: positiveCopy(value.AverageSellingPriceMinor), AverageDirectCostMinor: positiveCopy(value.AverageDirectCostMinor),
			VolumeMilli: volume, VolumeUnit: unit, RevenueMinor: positiveCopy(value.RevenueMinor), Coverage: value.Coverage})
	}
	return result
}

func aggregateFullCategoryEconomics(groups []OfferingGroupEconomics) (price, directCost, volume *int64, unit string) {
	var totalVolume, weightedPrice, weightedCost int64
	priceComplete, costComplete := true, true
	count := 0
	for _, group := range groups {
		if group.Coverage != entity.CoverageFullCategory || group.VolumeMilli == nil || *group.VolumeMilli <= 0 || group.VolumeUnit == "" {
			continue
		}
		if unit == "" {
			unit = group.VolumeUnit
		}
		if group.VolumeUnit != unit {
			return nil, nil, nil, ""
		}
		count++
		totalVolume += *group.VolumeMilli
		if group.AveragePriceMinor == nil {
			priceComplete = false
		} else {
			weightedPrice += *group.AveragePriceMinor * *group.VolumeMilli
		}
		if group.AverageDirectCostMinor == nil {
			costComplete = false
		} else {
			weightedCost += *group.AverageDirectCostMinor * *group.VolumeMilli
		}
	}
	if count == 0 || totalVolume <= 0 {
		return nil, nil, nil, ""
	}
	volume = int64Pointer(totalVolume)
	if priceComplete {
		price = int64Pointer(weightedPrice / totalVolume)
	}
	if costComplete {
		directCost = int64Pointer(weightedCost / totalVolume)
	}
	return price, directCost, volume, unit
}

func latestMoney(observations []entity.BusinessObservation, domain entity.ObservationDomain, metric string) *int64 {
	period := ""
	values := make(map[string]entity.BusinessObservation)
	for _, observation := range observations {
		if observation.Domain != domain || observation.Metric != metric || !usableQuality(observation.Quality) || !positive(observation.AmountMinor) || observation.CategoryID != nil || observation.ProductID != nil {
			continue
		}
		if observation.Period > period {
			period = observation.Period
			values = make(map[string]entity.BusinessObservation)
		}
		if observation.Period == period {
			key := strings.TrimSpace(observation.Dimension)
			if current, ok := values[key]; !ok || observationNewer(observation, current) {
				values[key] = observation
			}
		}
	}
	if len(values) == 0 {
		return nil
	}
	if total, ok := values[""]; ok {
		return positiveCopy(total.AmountMinor)
	}
	var sum int64
	for _, value := range values {
		sum += *value.AmountMinor
	}
	return int64Pointer(sum)
}

func latestQuantity(observations []entity.BusinessObservation, domain entity.ObservationDomain, metric string) (*int64, string) {
	var selected *entity.BusinessObservation
	for i := range observations {
		value := &observations[i]
		if value.Domain != domain || value.Metric != metric || !usableQuality(value.Quality) || !positive(value.ValueMilli) || strings.TrimSpace(value.Unit) == "" || value.CategoryID != nil || value.ProductID != nil {
			continue
		}
		if selected == nil || observationNewer(*value, *selected) {
			selected = value
		}
	}
	if selected == nil {
		return nil, ""
	}
	return positiveCopy(selected.ValueMilli), selected.Unit
}

func latestRate(observations []entity.BusinessObservation, metric string) *int32 {
	var selected *entity.BusinessObservation
	for i := range observations {
		value := &observations[i]
		if value.Domain != entity.ObservationEconomic || value.Metric != metric || !usableQuality(value.Quality) || value.RateBasisPoints == nil {
			continue
		}
		if selected == nil || observationNewer(*value, *selected) {
			selected = value
		}
	}
	if selected == nil {
		return nil
	}
	copy := *selected.RateBasisPoints
	return &copy
}

func usableQuality(quality entity.DataQuality) bool {
	return quality == entity.QualityExact || quality == entity.QualityApproximate
}

func containsCapability(capabilities []entity.BusinessCapability, expected entity.BusinessCapability) bool {
	for _, capability := range capabilities {
		if capability == expected {
			return true
		}
	}
	return false
}

func customerMetricApplicable(capabilities []entity.BusinessCapability) bool {
	for _, capability := range []entity.BusinessCapability{
		entity.CapabilityTransactionBased,
		entity.CapabilityServiceBased,
		entity.CapabilitySubscriptionBased,
		entity.CapabilityProjectBased,
		entity.CapabilityBookingBased,
	} {
		if containsCapability(capabilities, capability) {
			return true
		}
	}
	return false
}

func observationNewer(candidate, current entity.BusinessObservation) bool {
	if candidate.Period != current.Period {
		return candidate.Period > current.Period
	}
	if !candidate.UpdatedAt.Equal(current.UpdatedAt) {
		return candidate.UpdatedAt.After(current.UpdatedAt)
	}
	if !candidate.ObservedAt.Equal(current.ObservedAt) {
		return candidate.ObservedAt.After(current.ObservedAt)
	}
	if !candidate.CreatedAt.Equal(current.CreatedAt) {
		return candidate.CreatedAt.After(current.CreatedAt)
	}
	return candidate.ID > current.ID
}

func categoryEconomicsNewer(candidate, current entity.CategoryEconomics) bool {
	if candidate.Period != current.Period {
		return candidate.Period > current.Period
	}
	if !candidate.UpdatedAt.Equal(current.UpdatedAt) {
		return candidate.UpdatedAt.After(current.UpdatedAt)
	}
	if !candidate.CreatedAt.Equal(current.CreatedAt) {
		return candidate.CreatedAt.After(current.CreatedAt)
	}
	return candidate.ID > current.ID
}

func hasPositiveEconomics(value entity.CategoryEconomics) bool {
	return positive(value.AverageSellingPriceMinor) || positive(value.AverageDirectCostMinor) || positive(value.VolumeMilli) || positive(value.RevenueMinor)
}

func positive(value *int64) bool { return value != nil && *value > 0 }

func positiveCopy(value *int64) *int64 {
	if !positive(value) {
		return nil
	}
	return int64Pointer(*value)
}

func int64Pointer(value int64) *int64 { return &value }

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// AIContext is deliberately compact and cannot carry raw snapshot or history
// records. Optional, unavailable values are omitted from its JSON form.
//
// Stable compact JSON contract:
//   - b: business identity; t=type, st=subtype, m=model, s=stage, c=ISO
//     currency, ms=money units per one unit of c. Every money number below uses
//     this one scale; ms=1 means values are whole canonical currency units.
//   - bh: behavior; d=cost drivers, do=other driver, cl=cost-impact lag,
//     pl=repricing lag, cf=capacity flexibility, rd=resource dependency.
//   - x: current baseline; rev=authoritative recorded revenue, dc=effective
//     direct cost per volume unit, tdc=authoritative recorded total direct cost,
//     fc=fixed cost, p=effective price per unit, v=normalized volume, u=volume
//     unit, cap=normalized capacity, cus=normalized customer count, mk=marketing.
//   - e: economic changes in basis points; costBps=business cost change and
//     priceBps=selling-price change.
//   - g: offering groups; n=name, p=unit price, c=unit direct cost,
//     v=normalized volume, u=volume unit, r=recorded revenue, d=detail-only.
//   - ck: cross-checks; r/c are MATCH or MISMATCH for revenue/direct cost and
//     rd/cd are authoritative recorded total minus the implied per-unit total.
//   - miss: missing-signal codes.
//
// All v/cap/cus quantities are ordinary business units, never milli-scaled
// storage integers. Money values deliberately have no Minor/Milli API naming.
type AIContext struct {
	Business BusinessAI        `json:"b"`
	Behavior *BehaviorAI       `json:"bh,omitempty"`
	Baseline BaselineAI        `json:"x"`
	Economic *EconomicAI       `json:"e,omitempty"`
	Groups   []OfferingGroupAI `json:"g,omitempty"`
	Checks   *ConsistencyAI    `json:"ck,omitempty"`
	Missing  []string          `json:"miss,omitempty"`
}

type BusinessAI struct {
	Type       string `json:"t"`
	Subtype    string `json:"st,omitempty"`
	Model      string `json:"m"`
	Stage      string `json:"s,omitempty"`
	Currency   string `json:"c,omitempty"`
	MoneyScale int64  `json:"ms,omitempty"`
}

type BehaviorAI struct {
	CostDrivers                []string `json:"d,omitempty"`
	OtherCostDriver            *string  `json:"do,omitempty"`
	CostImpactLag              string   `json:"cl,omitempty"`
	RepricingLag               string   `json:"pl,omitempty"`
	CapacityFlexibility        string   `json:"cf,omitempty"`
	CriticalResourceDependency string   `json:"rd,omitempty"`
}

type BaselineAI struct {
	Revenue         *int64   `json:"rev,omitempty"`
	UnitDirectCost  *int64   `json:"dc,omitempty"`
	TotalDirectCost *int64   `json:"tdc,omitempty"`
	FixedCost       *int64   `json:"fc,omitempty"`
	UnitPrice       *int64   `json:"p,omitempty"`
	Volume          *float64 `json:"v,omitempty"`
	VolumeUnit      string   `json:"u,omitempty"`
	Capacity        *float64 `json:"cap,omitempty"`
	Customers       *float64 `json:"cus,omitempty"`
	MarketingSpend  *int64   `json:"mk,omitempty"`
}

type EconomicAI struct {
	BusinessCostChangeBPS *int32 `json:"costBps,omitempty"`
	SellingPriceChangeBPS *int32 `json:"priceBps,omitempty"`
}

type OfferingGroupAI struct {
	Name              string   `json:"n"`
	AveragePrice      *int64   `json:"p,omitempty"`
	AverageDirectCost *int64   `json:"c,omitempty"`
	Volume            *float64 `json:"v,omitempty"`
	VolumeUnit        string   `json:"u,omitempty"`
	Revenue           *int64   `json:"r,omitempty"`
	DetailOnly        bool     `json:"d,omitempty"`
}

type ConsistencyAI struct {
	RevenueStatus        ComparisonStatus `json:"r,omitempty"`
	RevenueDifference    *int64           `json:"rd,omitempty"`
	DirectCostStatus     ComparisonStatus `json:"c,omitempty"`
	DirectCostDifference *int64           `json:"cd,omitempty"`
}

type AIContextBuilder struct{}

func (AIContextBuilder) Build(context SimulationContext) AIContext {
	moneyScale := int64(0)
	if context.Business.Currency != "" {
		moneyScale = 1
	}
	result := AIContext{
		Business: BusinessAI{Type: string(context.Business.Type), Subtype: context.Business.Subtype, Model: string(context.Business.Model), Stage: context.Business.Stage, Currency: context.Business.Currency, MoneyScale: moneyScale},
		Baseline: BaselineAI{Revenue: context.Baseline.RevenueMinor, UnitDirectCost: context.Baseline.EffectiveDirectCostMinor,
			TotalDirectCost: context.Baseline.DirectCostMinor, FixedCost: context.Baseline.FixedCostMinor, UnitPrice: context.Baseline.EffectivePriceMinor,
			Volume:     normalizedMilli(context.Baseline.VolumeMilli),
			VolumeUnit: context.Baseline.VolumeUnit, Capacity: normalizedMilli(context.Baseline.CapacityMilli),
			Customers: normalizedMilli(context.Baseline.CustomersMilli), MarketingSpend: context.Baseline.MarketingSpendMinor},
		Missing: append([]string(nil), context.MissingSignals...),
	}
	if hasBehavior(context.Behavior) {
		result.Behavior = &BehaviorAI{CostDrivers: append([]string(nil), context.Behavior.CostDrivers...), OtherCostDriver: context.Behavior.CostDriversOther,
			CostImpactLag: context.Behavior.CostImpactLag, RepricingLag: context.Behavior.RepricingLag,
			CapacityFlexibility: context.Behavior.CapacityFlexibility, CriticalResourceDependency: context.Behavior.CriticalResourceDependency}
	}
	if context.Economic.BusinessCostChangeBPS != nil || context.Economic.SellingPriceChangeBPS != nil {
		result.Economic = &EconomicAI{BusinessCostChangeBPS: context.Economic.BusinessCostChangeBPS, SellingPriceChangeBPS: context.Economic.SellingPriceChangeBPS}
	}
	for _, group := range context.OfferingGroups {
		result.Groups = append(result.Groups, OfferingGroupAI{Name: group.Name, AveragePrice: group.AveragePriceMinor,
			AverageDirectCost: group.AverageDirectCostMinor, Volume: normalizedMilli(group.VolumeMilli), VolumeUnit: group.VolumeUnit,
			Revenue: group.RevenueMinor, DetailOnly: group.Coverage == entity.CoverageDetailOnly})
	}
	if context.Consistency.PriceVolumeRevenue.Status != "" || context.Consistency.UnitCostVolumeDirectCost.Status != "" {
		result.Checks = &ConsistencyAI{
			RevenueStatus: context.Consistency.PriceVolumeRevenue.Status, RevenueDifference: context.Consistency.PriceVolumeRevenue.DifferenceMinor,
			DirectCostStatus: context.Consistency.UnitCostVolumeDirectCost.Status, DirectCostDifference: context.Consistency.UnitCostVolumeDirectCost.DifferenceMinor,
		}
	}
	return result
}

func normalizedMilli(value *int64) *float64 {
	if value == nil {
		return nil
	}
	normalized := float64(*value) / 1000
	return &normalized
}

func hasBehavior(value entity.BusinessBehaviorProfile) bool {
	return len(value.CostDrivers) > 0 || value.CostDriversOther != nil || value.CostImpactLag != "" || value.RepricingLag != "" || value.CapacityFlexibility != "" || value.CriticalResourceDependency != ""
}

type InitialAIRequest struct {
	AIContext
	Request string `json:"q"`
}

func BuildInitialAIRequest(snapshot *stateapp.Snapshot, request string) InitialAIRequest {
	simulation := (SimulationContextBuilder{}).Build(snapshot)
	return InitialAIRequest{AIContext: (AIContextBuilder{}).Build(simulation), Request: strings.TrimSpace(request)}
}
