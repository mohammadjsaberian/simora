package state

import (
	"context"
	"strings"
	"time"

	"simora/internal/business/entity"
)

type observationValueKind string

const (
	observationMoney    observationValueKind = "MONEY"
	observationQuantity observationValueKind = "QUANTITY"
	observationRate     observationValueKind = "RATE"
	observationText     observationValueKind = "TEXT"
)

type metricDefinition struct {
	kind          observationValueKind
	unitRequired  bool
	dimensionMust bool
}

var allowedMetrics = map[entity.ObservationDomain]map[string]metricDefinition{
	entity.ObservationRevenue:   {"TOTAL_REVENUE": {kind: observationMoney}, "OFFERING_REVENUE": {kind: observationMoney}},
	entity.ObservationCost:      {"FIXED_COST": {kind: observationMoney}, "DIRECT_COST": {kind: observationMoney}},
	entity.ObservationDemand:    {"ACTUAL_VOLUME": {kind: observationQuantity, unitRequired: true}, "ORDERS": {kind: observationQuantity}, "TRANSACTIONS": {kind: observationQuantity}},
	entity.ObservationCapacity:  {"PRACTICAL_CAPACITY": {kind: observationQuantity, unitRequired: true}, "CAPACITY_CHANGE": {kind: observationRate}},
	entity.ObservationCustomer:  {"ACTIVE_CUSTOMERS": {kind: observationQuantity}, "NEW_CUSTOMERS": {kind: observationQuantity}, "RETURNING_CUSTOMERS": {kind: observationQuantity}, "CHURN_RATE": {kind: observationRate}},
	entity.ObservationMarketing: {"MARKETING_SPEND": {kind: observationMoney}, "LEADS": {kind: observationQuantity}, "CONVERSIONS": {kind: observationQuantity}, "ACQUIRED_CUSTOMERS": {kind: observationQuantity}},
	entity.ObservationPricing:   {"EFFECTIVE_SELLING_PRICE": {kind: observationMoney}, "EFFECTIVE_DIRECT_COST": {kind: observationMoney}},
	entity.ObservationEconomic:  {"GENERAL_INFLATION": {kind: observationRate}, "BUSINESS_COST_INFLATION": {kind: observationRate}, "SELLING_PRICE_CHANGE": {kind: observationRate}, "COST_DRIVER_INFLATION": {kind: observationRate, dimensionMust: true}, "PRICING_RESPONSE_LAG": {kind: observationText}},
	entity.ObservationEvent:     {"UNUSUAL_EVENT": {kind: observationText}},
}

func (s *Service) UpsertObservation(ctx context.Context, req ObservationRequest) (*entity.BusinessObservation, error) {
	definition, validMetric := allowedMetrics[req.Domain][req.Metric]
	if req.TenantID == 0 || !validMetric {
		return nil, invalid("valid observation domain and metric are required")
	}
	if req.Source == "" {
		req.Source = entity.SourceUserReported
	}
	if !validSource(req.Source) {
		return nil, invalid("invalid observation source")
	}
	if req.Quality == "" {
		req.Quality = entity.QualityExact
	}
	if !validQuality(req.Quality) {
		return nil, invalid("invalid observation quality")
	}
	if req.AmountMinor != nil && *req.AmountMinor < 0 {
		return nil, invalid("money must be non-negative")
	}
	if req.ValueMilli != nil && *req.ValueMilli < 0 {
		return nil, invalid("quantity must be non-negative")
	}
	if req.RateBasisPoints != nil && (*req.RateBasisPoints < -1000000 || *req.RateBasisPoints > 1000000) {
		return nil, invalid("rate is outside the supported range")
	}
	if req.Quality != entity.QualityUnknown && req.Quality != entity.QualitySkipped && req.AmountMinor == nil && req.ValueMilli == nil && req.RateBasisPoints == nil && req.TextValue == nil {
		return nil, invalid("observation value is required")
	}
	if err := validateObservationValue(definition, req); err != nil {
		return nil, err
	}
	business, err := s.business(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	if err := validateObservedPeriod(req.Period, time.Now(), businessLocation(business)); err != nil {
		return nil, err
	}
	if req.ObservedAt.IsZero() {
		req.ObservedAt = time.Now().UTC()
	}
	value := &entity.BusinessObservation{BusinessID: business.ID, Domain: req.Domain, Metric: req.Metric,
		Period: req.Period, CategoryID: req.CategoryID, ProductID: req.ProductID,
		Dimension: strings.TrimSpace(req.Dimension), AmountMinor: req.AmountMinor,
		ValueMilli: req.ValueMilli, Unit: strings.ToUpper(strings.TrimSpace(req.Unit)),
		RateBasisPoints: req.RateBasisPoints, TextValue: req.TextValue,
		Source: req.Source, Quality: req.Quality, ObservedAt: req.ObservedAt}
	if err := s.repository.UpsertObservation(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

func validateObservationValue(definition metricDefinition, req ObservationRequest) error {
	if definition.dimensionMust && strings.TrimSpace(req.Dimension) == "" {
		return invalid("this metric requires a driver or channel")
	}
	if req.Quality == entity.QualityUnknown || req.Quality == entity.QualitySkipped {
		if req.AmountMinor != nil || req.ValueMilli != nil || req.RateBasisPoints != nil || req.TextValue != nil {
			return invalid("unknown or skipped observations cannot include a value")
		}
		return nil
	}
	valid := false
	switch definition.kind {
	case observationMoney:
		valid = req.AmountMinor != nil && req.ValueMilli == nil && req.RateBasisPoints == nil && req.TextValue == nil
	case observationQuantity:
		valid = req.AmountMinor == nil && req.ValueMilli != nil && req.RateBasisPoints == nil && req.TextValue == nil
		if valid && definition.unitRequired && strings.TrimSpace(req.Unit) == "" {
			return invalid("quantity unit is required")
		}
	case observationRate:
		valid = req.AmountMinor == nil && req.ValueMilli == nil && req.RateBasisPoints != nil && req.TextValue == nil
	case observationText:
		valid = req.AmountMinor == nil && req.ValueMilli == nil && req.RateBasisPoints == nil && req.TextValue != nil && strings.TrimSpace(*req.TextValue) != ""
	}
	if !valid {
		return invalid("observation value does not match the metric type")
	}
	return nil
}

func (s *Service) ListObservations(ctx context.Context, req ListObservationsRequest) ([]entity.BusinessObservation, error) {
	if req.TenantID == 0 {
		return nil, invalid("tenant is required")
	}
	if req.Domain != "" {
		if _, ok := allowedMetrics[req.Domain]; !ok {
			return nil, invalid("invalid observation domain")
		}
	}
	if req.Period != "" && !periodPattern.MatchString(req.Period) {
		return nil, invalid("period must use YYYY-MM")
	}
	business, err := s.business(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	return s.repository.ListObservations(ctx, business.ID, req.Domain, req.Period)
}

func (s *Service) UpsertCategoryEconomics(ctx context.Context, req CategoryEconomicsRequest) (*entity.CategoryEconomics, error) {
	if req.TenantID == 0 || req.CategoryID == 0 {
		return nil, invalid("tenant and category are required")
	}
	if req.Coverage == "" {
		req.Coverage = entity.CoverageFullCategory
	}
	if req.Coverage != entity.CoverageFullCategory && req.Coverage != entity.CoverageDetailOnly {
		return nil, invalid("invalid aggregate coverage")
	}
	if req.Source == "" {
		req.Source = entity.SourceUserReported
	}
	if !validSource(req.Source) {
		return nil, invalid("invalid source")
	}
	if req.Quality == "" {
		req.Quality = entity.QualityExact
	}
	if !validQuality(req.Quality) {
		return nil, invalid("invalid quality")
	}
	for _, value := range []*int64{req.AverageSellingPriceMinor, req.AverageDirectCostMinor, req.VolumeMilli, req.RevenueMinor} {
		if value != nil && *value < 0 {
			return nil, invalid("economic values must be non-negative")
		}
	}
	if req.Quality == entity.QualityUnknown || req.Quality == entity.QualitySkipped {
		if req.AverageSellingPriceMinor != nil || req.AverageDirectCostMinor != nil || req.VolumeMilli != nil || req.RevenueMinor != nil {
			return nil, invalid("unknown category economics cannot include values")
		}
	} else if req.AverageSellingPriceMinor == nil && req.AverageDirectCostMinor == nil && req.VolumeMilli == nil && req.RevenueMinor == nil {
		return nil, invalid("at least one category economic value is required")
	}
	if req.VolumeMilli != nil && strings.TrimSpace(req.VolumeUnit) == "" {
		return nil, invalid("volume unit is required")
	}
	business, err := s.business(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	if err := validateObservedPeriod(req.Period, time.Now(), businessLocation(business)); err != nil {
		return nil, err
	}
	if _, err := s.categories.GetByID(ctx, business.ID, req.CategoryID); err != nil {
		return nil, err
	}
	value := &entity.CategoryEconomics{BusinessID: business.ID, CategoryID: req.CategoryID, Period: req.Period,
		AverageSellingPriceMinor: req.AverageSellingPriceMinor, AverageDirectCostMinor: req.AverageDirectCostMinor,
		VolumeMilli: req.VolumeMilli, VolumeUnit: strings.ToUpper(strings.TrimSpace(req.VolumeUnit)),
		RevenueMinor: req.RevenueMinor, Coverage: req.Coverage, Source: req.Source, Quality: req.Quality}
	if err := s.repository.UpsertCategoryEconomics(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

func (s *Service) ListCategoryEconomics(ctx context.Context, tenantID uint64, period string) ([]entity.CategoryEconomics, error) {
	if tenantID == 0 {
		return nil, invalid("tenant is required")
	}
	if period != "" && !periodPattern.MatchString(period) {
		return nil, invalid("period must use YYYY-MM")
	}
	business, err := s.business(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.repository.ListCategoryEconomics(ctx, business.ID, period)
}
