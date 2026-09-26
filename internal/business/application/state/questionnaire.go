package state

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (s *Service) GetQuestionnaire(ctx context.Context, req QuestionnaireRequest) (*QuestionnaireState, error) {
	if req.TenantID == 0 || !validMode(req.Mode) {
		return nil, invalid("valid tenant and questionnaire mode are required")
	}
	business, err := s.business(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	location, err := time.LoadLocation(business.Timezone)
	if err != nil {
		location = time.UTC
	}
	period, err := normalizePeriod(req.Mode, req.Period, time.Now(), location)
	if err != nil {
		return nil, err
	}
	session, err := s.repository.GetOrCreateSession(ctx, business.ID, req.Mode, period)
	if err != nil {
		return nil, err
	}
	answers, err := s.repository.GetAnswers(ctx, session.ID)
	if err != nil {
		return nil, err
	}
	return buildQuestionnaireState(business, session, answers), nil
}

func (s *Service) AnswerQuestion(ctx context.Context, req AnswerRequest) (*QuestionnaireState, error) {
	state, err := s.GetQuestionnaire(ctx, req.QuestionnaireRequest)
	if err != nil {
		return nil, err
	}
	var definition *entity.QuestionDefinition
	for i := range state.Questions {
		if state.Questions[i].Definition.ID == req.QuestionID {
			definition = &state.Questions[i].Definition
			break
		}
	}
	if definition == nil {
		return nil, invalid("question is not relevant to this business")
	}
	if !validQuality(req.Quality) {
		return nil, invalid("invalid answer quality")
	}
	if req.Quality == entity.QualityUnknown && !definition.AllowUnknown {
		return nil, invalid("this question does not allow an unknown answer")
	}
	if req.Quality == entity.QualityApproximate && !definition.AllowApproximate {
		return nil, invalid("this question does not allow an approximate answer")
	}
	if (req.Quality == entity.QualityExact || req.Quality == entity.QualityApproximate) && !validateQuestionValue(*definition, req.Value) {
		return nil, invalid("answer value is invalid")
	}
	if req.Quality == entity.QualityUnknown || req.Quality == entity.QualitySkipped {
		req.Value = json.RawMessage("null")
	}
	business, err := s.business(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	if err := s.applyProfileAnswer(ctx, business, req.QuestionID, req.Value, req.Quality); err != nil {
		return nil, err
	}
	answer := entity.QuestionnaireAnswer{SessionID: state.Session.ID, QuestionID: req.QuestionID, Value: req.Value,
		Quality: req.Quality, Source: entity.SourceUserReported, ObservedAt: time.Now().UTC()}
	if err := s.repository.UpsertAnswer(ctx, state.Session.ID, answer, req.QuestionID); err != nil {
		return nil, err
	}
	if state.Session.Mode == entity.QuestionnaireMonthlyCheckin {
		if err := s.projectAnswers(ctx, business, state.Session, map[string]entity.QuestionnaireAnswer{req.QuestionID: answer}); err != nil {
			return nil, err
		}
	}
	return s.GetQuestionnaire(ctx, req.QuestionnaireRequest)
}

func (s *Service) CompleteQuestionnaire(ctx context.Context, req QuestionnaireRequest) (*QuestionnaireState, error) {
	state, err := s.GetQuestionnaire(ctx, req)
	if err != nil {
		return nil, err
	}
	missing := make([]string, 0)
	for _, question := range state.Questions {
		if question.Definition.Importance != entity.QuestionRequired {
			continue
		}
		if question.Answer == nil || question.Answer.Quality == entity.QualitySkipped ||
			(question.Answer.Quality == entity.QualityUnknown && !question.Definition.AllowUnknown) {
			missing = append(missing, question.Definition.ID)
		}
	}
	if len(missing) > 0 {
		return nil, richerror.New("application.state.CompleteQuestionnaire").WithKind(richerror.KindInvalid).
			WithMessage("required answers are missing: " + strings.Join(missing, ", "))
	}
	business, err := s.business(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	answers := make(map[string]entity.QuestionnaireAnswer, state.CompletedCount)
	for _, question := range state.Questions {
		if question.Answer != nil {
			answers[question.Definition.ID] = *question.Answer
		}
	}
	if err := s.projectAnswers(ctx, business, state.Session, answers); err != nil {
		return nil, err
	}
	if req.Mode == entity.QuestionnaireOnboarding {
		business.SetupCompleted = true
		if err := s.businesses.Update(ctx, business); err != nil {
			return nil, err
		}
	}
	if err := s.repository.CompleteSession(ctx, state.Session.ID); err != nil {
		return nil, err
	}
	return s.GetQuestionnaire(ctx, req)
}

func buildQuestionnaireState(business *entity.Business, session *entity.QuestionnaireSession, answers map[string]entity.QuestionnaireAnswer) *QuestionnaireState {
	definitions := onboardingDefinitions(business)
	if session.Mode == entity.QuestionnaireMonthlyCheckin {
		definitions = monthlyDefinitions(business)
	}
	capabilities := entity.ResolveCapabilities(business.BusinessType, valueOrEmpty(business.BusinessSubtype), business.BusinessModel)
	questions := make([]QuestionState, 0, len(definitions))
	completed := 0
	for _, definition := range definitions {
		if !relevant(definition, capabilities, answers) {
			continue
		}
		question := QuestionState{Definition: definition}
		if answer, ok := answers[definition.ID]; ok && answerStillValid(definition, answer) {
			answerCopy := answer
			question.Answer = &answerCopy
			completed++
		}
		questions = append(questions, question)
	}
	return &QuestionnaireState{Session: *session, Questions: questions, CompletedCount: completed, TotalCount: len(questions)}
}

func relevant(definition entity.QuestionDefinition, capabilities []entity.BusinessCapability, answers map[string]entity.QuestionnaireAnswer) bool {
	if len(definition.CapabilitiesAny) > 0 {
		found := false
		for _, wanted := range definition.CapabilitiesAny {
			for _, actual := range capabilities {
				if wanted == actual {
					found = true
					break
				}
			}
		}
		if !found {
			return false
		}
	}
	for questionID, expected := range definition.AnswerEquals {
		answer, ok := answers[questionID]
		if !ok || answer.Quality == entity.QualityUnknown || answer.Quality == entity.QualitySkipped {
			return false
		}
		if strings.TrimSpace(string(answer.Value)) != expected && strings.Trim(string(answer.Value), `"`) != expected {
			return false
		}
	}
	for _, questionID := range definition.AnsweredAll {
		answer, ok := answers[questionID]
		if !ok || answer.Quality == entity.QualityUnknown || answer.Quality == entity.QualitySkipped {
			return false
		}
	}
	if len(definition.AnsweredAny) > 0 {
		found := false
		for _, questionID := range definition.AnsweredAny {
			answer, ok := answers[questionID]
			if ok && answer.Quality != entity.QualityUnknown && answer.Quality != entity.QualitySkipped {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func answerStillValid(definition entity.QuestionDefinition, answer entity.QuestionnaireAnswer) bool {
	if answer.Quality == entity.QualityUnknown {
		return definition.AllowUnknown
	}
	if answer.Quality == entity.QualitySkipped {
		return definition.Importance != entity.QuestionRequired
	}
	return validateQuestionValue(definition, answer.Value)
}

func validateQuestionValue(definition entity.QuestionDefinition, value json.RawMessage) bool {
	if !validateJSON(value) {
		return false
	}
	switch definition.Type {
	case entity.QuestionText:
		var text string
		return json.Unmarshal(value, &text) == nil && strings.TrimSpace(text) != ""
	case entity.QuestionSingleChoice:
		var selected string
		if json.Unmarshal(value, &selected) != nil {
			return false
		}
		for _, item := range definition.Options {
			if item.Value == selected {
				return true
			}
		}
		return false
	case entity.QuestionMultiChoice:
		var selected []string
		if json.Unmarshal(value, &selected) != nil || len(selected) == 0 || (definition.MaxSelections > 0 && len(selected) > definition.MaxSelections) {
			return false
		}
		seen := make(map[string]bool, len(selected))
		for _, value := range selected {
			optionValue := value
			if strings.HasPrefix(value, "OTHER:") && definition.AllowOtherText {
				if len([]rune(strings.TrimSpace(strings.TrimPrefix(value, "OTHER:")))) > 120 {
					return false
				}
				optionValue = "OTHER"
			}
			if seen[optionValue] || !hasQuestionOption(definition.Options, optionValue) {
				return false
			}
			seen[optionValue] = true
		}
		return true
	case entity.QuestionBoolean:
		var selected bool
		return json.Unmarshal(value, &selected) == nil
	case entity.QuestionMoney, entity.QuestionNumber:
		value, ok := jsonInt64(value)
		return ok && value >= 0
	case entity.QuestionPercentage:
		value, ok := jsonInt64(value)
		return ok && value >= -1000000 && value <= 1000000
	default:
		return false
	}
}

func hasQuestionOption(options []entity.QuestionOption, value string) bool {
	for _, item := range options {
		if item.Value == value {
			return true
		}
	}
	return false
}

func jsonInt64(value json.RawMessage) (int64, bool) {
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.UseNumber()
	var number json.Number
	if err := decoder.Decode(&number); err != nil {
		return 0, false
	}
	parsed, err := strconv.ParseInt(string(number), 10, 64)
	return parsed, err == nil
}

func jsonString(value json.RawMessage) (string, bool) {
	var result string
	return result, json.Unmarshal(value, &result) == nil
}

func (s *Service) applyProfileAnswer(ctx context.Context, business *entity.Business, questionID string, value json.RawMessage, quality entity.DataQuality) error {
	if quality == entity.QualityUnknown || quality == entity.QualitySkipped {
		return nil
	}
	text, ok := jsonString(value)
	if !ok && strings.HasPrefix(questionID, "profile.") {
		return invalid("profile answer must be text")
	}
	switch questionID {
	case "profile.name":
		text = strings.TrimSpace(text)
		if len([]rune(text)) < 2 || len([]rune(text)) > 255 {
			return invalid("business name is invalid")
		}
		business.Name = text
	case "profile.type":
		businessType := entity.BusinessType(text)
		if !businessType.IsValid() {
			return invalid("invalid business type")
		}
		business.BusinessType = businessType
		if business.BusinessSubtype != nil && !entity.IsValidBusinessSubtype(businessType, *business.BusinessSubtype) {
			business.BusinessSubtype = nil
		}
	case "profile.subtype":
		if !entity.IsValidBusinessSubtype(business.BusinessType, text) {
			return invalid("business subtype does not belong to business type")
		}
		business.BusinessSubtype = &text
	case "profile.model":
		model := entity.BusinessModel(text)
		if !model.IsValid() {
			return invalid("invalid business model")
		}
		business.BusinessModel = model
	case "profile.country":
		if len(text) != 2 {
			return invalid("invalid country")
		}
		business.Country = &text
	case "profile.currency":
		if len(text) != 3 {
			return invalid("invalid currency")
		}
		business.Currency = text
	case "profile.timezone":
		if _, err := time.LoadLocation(text); err != nil {
			return invalid("invalid timezone")
		}
		business.Timezone = text
	case "profile.stage":
		business.Stage = &text
	case "profile.size":
		business.ApproximateSize = &text
	case "offerings.granularity":
		granularity := entity.OfferingGranularity(text)
		if !granularity.IsValid() {
			return invalid("invalid offering granularity")
		}
		business.Granularity = granularity
	default:
		return nil
	}
	return s.businesses.Update(ctx, business)
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func answerInt(answers map[string]entity.QuestionnaireAnswer, id string) (*int64, entity.DataQuality) {
	answer, ok := answers[id]
	if !ok || answer.Quality == entity.QualityUnknown || answer.Quality == entity.QualitySkipped {
		return nil, answer.Quality
	}
	value, valid := jsonInt64(answer.Value)
	if !valid {
		return nil, answer.Quality
	}
	return &value, answer.Quality
}

func (s *Service) projectAnswers(ctx context.Context, business *entity.Business, session entity.QuestionnaireSession, answers map[string]entity.QuestionnaireAnswer) error {
	period := session.Period
	if period == "INITIAL" {
		location, _ := time.LoadLocation(business.Timezone)
		if location == nil {
			location = time.UTC
		}
		period = time.Now().In(location).Format("2006-01")
	}
	if session.Mode == entity.QuestionnaireOnboarding {
		if err := s.projectCategoryEconomics(ctx, business, period, answers); err != nil {
			return err
		}
	}
	mappings := map[string]struct {
		domain                        entity.ObservationDomain
		metric, dimension, unit, kind string
	}{
		"financial.monthly_revenue":        {domain: entity.ObservationRevenue, metric: "TOTAL_REVENUE", kind: "money"},
		"cost.fixed_monthly":               {domain: entity.ObservationCost, metric: "FIXED_COST", kind: "money"},
		"cost.raw_material_monthly":        {domain: entity.ObservationCost, metric: "DIRECT_COST", dimension: "RAW_MATERIALS", kind: "money"},
		"cost.inventory_purchase_monthly":  {domain: entity.ObservationCost, metric: "DIRECT_COST", dimension: "INVENTORY_PURCHASES", kind: "money"},
		"cost.consumables_monthly":         {domain: entity.ObservationCost, metric: "DIRECT_COST", dimension: "CONSUMABLES", kind: "money"},
		"operations.capacity":              {domain: entity.ObservationCapacity, metric: "PRACTICAL_CAPACITY", kind: "quantity"},
		"customers.active":                 {domain: entity.ObservationCustomer, metric: "ACTIVE_CUSTOMERS", unit: "CUSTOMERS", kind: "quantity"},
		"marketing.monthly_spend":          {domain: entity.ObservationMarketing, metric: "MARKETING_SPEND", kind: "money"},
		"economic.general_inflation":       {domain: entity.ObservationEconomic, metric: "GENERAL_INFLATION", kind: "rate"},
		"economic.business_cost_inflation": {domain: entity.ObservationEconomic, metric: "BUSINESS_COST_INFLATION", kind: "rate"},
		"economic.selling_price_change":    {domain: entity.ObservationEconomic, metric: "SELLING_PRICE_CHANGE", kind: "rate"},
		"economic.pricing_response_lag":    {domain: entity.ObservationEconomic, metric: "PRICING_RESPONSE_LAG", kind: "text"},
		"monthly.revenue":                  {domain: entity.ObservationRevenue, metric: "TOTAL_REVENUE", kind: "money"},
		"monthly.volume":                   {domain: entity.ObservationDemand, metric: "ACTUAL_VOLUME", kind: "quantity"},
		"monthly.direct_cost":              {domain: entity.ObservationCost, metric: "DIRECT_COST", kind: "money"},
		"monthly.fixed_cost":               {domain: entity.ObservationCost, metric: "FIXED_COST", kind: "money"},
		"monthly.customers":                {domain: entity.ObservationCustomer, metric: "ACTIVE_CUSTOMERS", unit: "CUSTOMERS", kind: "quantity"},
		"monthly.capacity":                 {domain: entity.ObservationCapacity, metric: "PRACTICAL_CAPACITY", kind: "quantity"},
		"monthly.cost_change_rate":         {domain: entity.ObservationEconomic, metric: "BUSINESS_COST_INFLATION", kind: "rate"},
		"monthly.selling_price_change":     {domain: entity.ObservationEconomic, metric: "SELLING_PRICE_CHANGE", kind: "rate"},
		"monthly.marketing_spend":          {domain: entity.ObservationMarketing, metric: "MARKETING_SPEND", kind: "money"},
		"monthly.unusual_event":            {domain: entity.ObservationEvent, metric: "UNUSUAL_EVENT", kind: "text"},
	}
	for id, mapping := range mappings {
		answer, ok := answers[id]
		if !ok {
			continue
		}
		observation := entity.BusinessObservation{BusinessID: business.ID, Domain: mapping.domain, Metric: mapping.metric,
			Period: period, Dimension: mapping.dimension, Unit: mapping.unit, Source: entity.SourceUserReported,
			Quality: answer.Quality, ObservedAt: answer.ObservedAt}
		if id == "monthly.volume" {
			observation.Unit = primaryActivityUnit(business)
		}
		if id == "operations.capacity" || id == "monthly.capacity" {
			observation.Unit = primaryActivityUnit(business)
		}
		if answer.Quality != entity.QualityUnknown && answer.Quality != entity.QualitySkipped {
			switch mapping.kind {
			case "money":
				value, _ := jsonInt64(answer.Value)
				observation.AmountMinor = &value
			case "quantity":
				value, _ := jsonInt64(answer.Value)
				observation.ValueMilli = &value
			case "rate":
				value, _ := jsonInt64(answer.Value)
				converted := int32(value)
				observation.RateBasisPoints = &converted
			case "text":
				value, _ := jsonString(answer.Value)
				observation.TextValue = &value
			}
		}
		if err := s.repository.UpsertObservation(ctx, &observation); err != nil {
			return fmt.Errorf("project %s: %w", id, err)
		}
	}
	return nil
}

func (s *Service) projectCategoryEconomics(ctx context.Context, business *entity.Business, period string, answers map[string]entity.QuestionnaireAnswer) error {
	nameAnswer, ok := answers["offerings.group_name"]
	if !ok {
		return nil
	}
	name, ok := jsonString(nameAnswer.Value)
	if !ok {
		return nil
	}
	name = strings.TrimSpace(name)
	categories, err := s.categories.GetByBusinessID(ctx, business.ID)
	if err != nil {
		return err
	}
	var category *entity.Category
	for i := range categories {
		if strings.EqualFold(categories[i].Name, name) {
			category = &categories[i]
			break
		}
	}
	if category == nil {
		category = &entity.Category{BusinessID: business.ID, Name: name}
		if err := s.categories.Create(ctx, category); err != nil {
			if !richerror.IsAlreadyExists(err) {
				return err
			}
			categories, listErr := s.categories.GetByBusinessID(ctx, business.ID)
			if listErr != nil {
				return listErr
			}
			category = nil
			for i := range categories {
				if strings.EqualFold(categories[i].Name, name) {
					category = &categories[i]
					break
				}
			}
			if category == nil {
				return fmt.Errorf("category %q exists but could not be resolved", name)
			}
		}
	}
	price, priceQuality := answerInt(answers, "offerings.average_price")
	cost, costQuality := answerInt(answers, "offerings.direct_cost")
	volume, volumeQuality := answerInt(answers, "offerings.volume")
	unit := primaryActivityUnit(business)
	if unitAnswer, ok := answers["offerings.volume_unit"]; ok && unitAnswer.Quality != entity.QualityUnknown && unitAnswer.Quality != entity.QualitySkipped {
		if selected, valid := jsonString(unitAnswer.Value); valid && hasQuestionOption(volumeUnitOptions(business), selected) {
			unit = selected
		}
	}
	quality := projectedEconomicsQuality(
		projectedEconomicValue{value: price, quality: priceQuality},
		projectedEconomicValue{value: cost, quality: costQuality},
		projectedEconomicValue{value: volume, quality: volumeQuality},
	)
	coverage := entity.CoverageFullCategory
	if business.Granularity == entity.OfferingGranularityDetailed {
		coverage = entity.CoverageDetailOnly
	}
	return s.repository.UpsertCategoryEconomics(ctx, &entity.CategoryEconomics{BusinessID: business.ID, CategoryID: category.ID,
		Period: period, AverageSellingPriceMinor: price, AverageDirectCostMinor: cost, VolumeMilli: volume,
		VolumeUnit: unit, Coverage: coverage, Source: entity.SourceUserReported, Quality: quality})
}

func primaryActivityUnit(business *entity.Business) string {
	switch business.BusinessType {
	case entity.BusinessTypeRetail:
		return "TRANSACTIONS"
	case entity.BusinessTypeServices:
		return "SESSIONS"
	case entity.BusinessTypeManufacturing, entity.BusinessTypeAgriculture:
		return "UNITS_PRODUCED"
	case entity.BusinessTypeFoodAndBeverage:
		return "ORDERS"
	case entity.BusinessTypeTechnology:
		if business.BusinessModel == entity.BusinessModelSubscription {
			return "SUBSCRIPTIONS"
		}
		return "CUSTOMERS"
	case entity.BusinessTypeHealthcare:
		return "PATIENT_VISITS"
	case entity.BusinessTypeEducation:
		return "STUDENTS"
	case entity.BusinessTypeConstruction, entity.BusinessTypeProfessional, entity.BusinessTypeEntertainmentMedia:
		return "PROJECTS"
	case entity.BusinessTypeTransportation:
		return "ORDERS"
	case entity.BusinessTypeHospitality:
		return "BOOKINGS"
	default:
		return "UNITS"
	}
}

type projectedEconomicValue struct {
	value   *int64
	quality entity.DataQuality
}

// Category economics has one quality marker for several optional values. Only
// populated values participate: unknown/skipped answers must not downgrade a
// different value that the user supplied. Approximate is the conservative
// aggregate when any populated value is approximate.
func projectedEconomicsQuality(values ...projectedEconomicValue) entity.DataQuality {
	quality := entity.QualityUnknown
	for _, item := range values {
		if item.value == nil {
			continue
		}
		if item.quality == entity.QualityApproximate {
			return entity.QualityApproximate
		}
		if item.quality == entity.QualityExact {
			quality = entity.QualityExact
		}
	}
	return quality
}
