package state

import (
	"context"
	"sort"
	"time"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (s *Service) GetSnapshot(ctx context.Context, tenantID uint64) (*Snapshot, error) {
	if tenantID == 0 {
		return nil, invalid("tenant is required")
	}
	business, err := s.business(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	categories, err := s.categories.GetByBusinessID(ctx, business.ID)
	if err != nil {
		return nil, err
	}
	products, err := s.products.GetByBusinessID(ctx, business.ID)
	if err != nil {
		return nil, err
	}
	economics, err := s.repository.ListCategoryEconomics(ctx, business.ID, "")
	if err != nil {
		return nil, err
	}
	observations, err := s.repository.ListObservations(ctx, business.ID, "", "")
	if err != nil {
		return nil, err
	}
	behavior := entity.BusinessBehaviorProfile{}
	if session, sessionErr := s.repository.GetSession(ctx, business.ID, entity.QuestionnaireOnboarding, "INITIAL"); sessionErr == nil {
		answers, answersErr := s.repository.GetAnswers(ctx, session.ID)
		if answersErr != nil {
			return nil, answersErr
		}
		behavior = behaviorProfileFromAnswers(business, answers)
	} else if !richerror.IsNotFound(sessionErr) {
		return nil, sessionErr
	}
	now := time.Now()
	quality := calculateQuality(business, economics, observations)
	monthly := s.monthlySummary(ctx, business, now)
	monthlyHistory, err := s.monthlyHistory(ctx, business, now)
	if err != nil {
		return nil, err
	}
	return &Snapshot{Profile: *business, Behavior: behavior, Capabilities: entity.ResolveCapabilities(business.BusinessType, valueOrEmpty(business.BusinessSubtype), business.BusinessModel),
		Categories: categories, Products: products, CategoryEconomics: economics,
		Observations: observations, Quality: quality, Monthly: monthly, MonthlyHistory: monthlyHistory, GeneratedAt: now.UTC()}, nil
}

func calculateQuality(business *entity.Business, economics []entity.CategoryEconomics, observations []entity.BusinessObservation) QualitySummary {
	profilePresent := 0
	for _, present := range []bool{business.Name != "", business.BusinessType.IsValid(), business.BusinessSubtype != nil,
		business.BusinessModel.IsValid(), business.Country != nil, len(business.Currency) == 3, business.Timezone != "", business.Granularity.IsValid()} {
		if present {
			profilePresent++
		}
	}
	profile := int32(profilePresent * 100 / 8)
	hasRevenue, hasFixedCost, hasDirectCost, hasDemand := false, false, false, false
	economicKinds := map[string]bool{}
	confidenceTotal, confidenceCount := 0, 0
	for _, value := range observations {
		usable := value.Quality == entity.QualityExact || value.Quality == entity.QualityApproximate
		switch {
		case usable && value.Domain == entity.ObservationRevenue && positiveInt64(value.AmountMinor):
			hasRevenue = true
		case usable && value.Domain == entity.ObservationCost && value.Metric == "FIXED_COST" && positiveInt64(value.AmountMinor):
			hasFixedCost = true
		case usable && value.Domain == entity.ObservationCost && value.Metric == "DIRECT_COST" && positiveInt64(value.AmountMinor):
			hasDirectCost = true
		case usable && value.Domain == entity.ObservationDemand && positiveInt64(value.ValueMilli) && value.Unit != "":
			hasDemand = true
		case usable && value.Domain == entity.ObservationEconomic && (value.RateBasisPoints != nil || value.TextValue != nil):
			economicKinds[value.Metric] = true
		}
		confidenceTotal += qualityWeight(value.Quality)
		confidenceCount++
	}
	hasPrice, hasVolume := false, false
	for _, value := range economics {
		usable := value.Quality == entity.QualityExact || value.Quality == entity.QualityApproximate
		if usable && positiveInt64(value.AverageSellingPriceMinor) {
			hasPrice = true
		}
		if usable && positiveInt64(value.AverageDirectCostMinor) {
			hasDirectCost = true
		}
		if usable && positiveInt64(value.VolumeMilli) && value.VolumeUnit != "" {
			hasVolume = true
			hasDemand = true
		}
		confidenceTotal += qualityWeight(value.Quality)
		confidenceCount++
	}
	financial := scoreBools(hasRevenue, hasPrice)
	cost := scoreBools(hasFixedCost, hasDirectCost)
	demand := scoreBools(hasDemand)
	// General inflation is external context when available; users are not
	// penalized for not entering a macroeconomic figure manually.
	economic := scoreBools(economicKinds["BUSINESS_COST_INFLATION"], economicKinds["SELLING_PRICE_CHANGE"])
	confidence := int32(0)
	if confidenceCount > 0 {
		confidence = int32(confidenceTotal / confidenceCount)
	}
	overall := (profile + financial + cost + demand + economic) / 5
	readiness := scoreBools(profile == 100, hasPrice, hasDirectCost, hasVolume, hasRevenue)
	recommendations := make([]string, 0)
	if !hasPrice {
		recommendations = append(recommendations, "ADD_EFFECTIVE_PRICE")
	}
	if !hasDirectCost {
		recommendations = append(recommendations, "ADD_DIRECT_COST")
	}
	if !hasVolume {
		recommendations = append(recommendations, "ADD_DEMAND_VOLUME")
	}
	if !hasRevenue {
		recommendations = append(recommendations, "ADD_MONTHLY_REVENUE")
	}
	if len(economicKinds) == 0 {
		recommendations = append(recommendations, "ADD_ECONOMIC_CONTEXT")
	}
	return QualitySummary{ProfileCompleteness: profile, FinancialBaseline: financial, CostStructure: cost,
		DemandData: demand, EconomicContext: economic, OverallCompleteness: overall,
		DataConfidence: confidence, SimulationReadiness: readiness, Recommendations: recommendations}
}

func positiveInt64(value *int64) bool {
	return value != nil && *value > 0
}

func scoreBools(values ...bool) int32 {
	if len(values) == 0 {
		return 0
	}
	count := 0
	for _, value := range values {
		if value {
			count++
		}
	}
	return int32(count * 100 / len(values))
}

func qualityWeight(value entity.DataQuality) int {
	switch value {
	case entity.QualityExact:
		return 100
	case entity.QualityApproximate:
		return 65
	default:
		return 0
	}
}

func (s *Service) monthlySummary(ctx context.Context, business *entity.Business, now time.Time) MonthlySummary {
	location, err := time.LoadLocation(business.Timezone)
	if err != nil {
		location = time.UTC
	}
	period := now.In(location).Format("2006-01")
	return s.monthlySummaryForPeriod(ctx, business, now, period)
}

func (s *Service) monthlySummaryForPeriod(ctx context.Context, business *entity.Business, now time.Time, period string) MonthlySummary {
	location, err := time.LoadLocation(business.Timezone)
	if err != nil {
		location = time.UTC
	}
	currentPeriod := now.In(location).Format("2006-01")
	session, err := s.repository.GetSession(ctx, business.ID, entity.QuestionnaireMonthlyCheckin, period)
	if err == nil && session.Status == entity.QuestionnaireComplete {
		return MonthlySummary{Period: period, Status: entity.MonthlyComplete, NextRecommendation: "NEXT_MONTH"}
	}
	hasAnswers := false
	if err == nil {
		answers, answersErr := s.repository.GetAnswers(ctx, session.ID)
		hasAnswers = answersErr == nil && len(answers) > 0
	}
	if period < currentPeriod {
		return MonthlySummary{Period: period, Status: entity.MonthlyOverdue, Missing: []string{"COMPLETE_MONTHLY_CHECKIN"}, NextRecommendation: "RESUME_MONTHLY_CHECKIN"}
	}
	if hasAnswers {
		return MonthlySummary{Period: period, Status: entity.MonthlyInProgress, Missing: []string{"COMPLETE_MONTHLY_CHECKIN"}, NextRecommendation: "RESUME_MONTHLY_CHECKIN"}
	}
	return MonthlySummary{Period: period, Status: entity.MonthlyDue, Missing: []string{"MONTHLY_REVENUE", "MAJOR_COST_CHANGES"}, NextRecommendation: "START_MONTHLY_CHECKIN"}
}

func (s *Service) monthlyHistory(ctx context.Context, business *entity.Business, now time.Time) ([]MonthlySummary, error) {
	location := businessLocation(business)
	currentPeriod := now.In(location).Format("2006-01")
	sessions, err := s.repository.ListSessions(ctx, business.ID, entity.QuestionnaireMonthlyCheckin)
	if err != nil {
		return nil, err
	}
	periods := map[string]struct{}{currentPeriod: {}}
	for _, session := range sessions {
		if session.Period <= currentPeriod {
			periods[session.Period] = struct{}{}
		}
	}
	keys := make([]string, 0, len(periods))
	for period := range periods {
		keys = append(keys, period)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	result := make([]MonthlySummary, 0, len(keys))
	for _, period := range keys {
		result = append(result, s.monthlySummaryForPeriod(ctx, business, now, period))
	}
	return result, nil
}
