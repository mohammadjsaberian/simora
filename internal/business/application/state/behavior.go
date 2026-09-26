package state

import (
	"encoding/json"
	"strings"

	"simora/internal/business/entity"
)

const (
	behaviorCostDrivers                = "behavior.cost_drivers"
	behaviorCostImpactLag              = "behavior.cost_impact_lag"
	behaviorRepricingLag               = "behavior.repricing_lag"
	behaviorCapacityFlexibility        = "behavior.capacity_flexibility"
	behaviorCriticalResourceDependency = "behavior.critical_resource_dependency"
)

var behaviorQuestionIDs = []string{
	behaviorCostDrivers,
	behaviorCostImpactLag,
	behaviorRepricingLag,
	behaviorCapacityFlexibility,
	behaviorCriticalResourceDependency,
}

type behaviorKey struct {
	businessType entity.BusinessType
	subtype      string
}

type behaviorPresentation struct {
	costDriverOptions []string
}

func drivers(values ...string) behaviorPresentation {
	return behaviorPresentation{costDriverOptions: append(values, "OTHER")}
}

var behaviorPresentations = map[behaviorKey]behaviorPresentation{
	{entity.BusinessTypeRetail, "FASHION"}:                      drivers("GOODS_PURCHASE", "EXCHANGE_RATE", "SHIPPING", "LABOR", "RENT", "MARKETING"),
	{entity.BusinessTypeRetail, "GOLD_JEWELRY"}:                 drivers("PRECIOUS_METALS", "EXCHANGE_RATE", "MAKING_FEES", "TRANSACTION_FEES", "LABOR", "RENT"),
	{entity.BusinessTypeRetail, "ELECTRONICS"}:                  drivers("GOODS_PURCHASE", "EXCHANGE_RATE", "SHIPPING", "WARRANTY_RETURNS", "LABOR", "RENT"),
	{entity.BusinessTypeRetail, "GROCERY"}:                      drivers("GOODS_PURCHASE", "SPOILAGE", "SHIPPING", "LABOR", "RENT", "ENERGY"),
	{entity.BusinessTypeRetail, "BEAUTY"}:                       drivers("GOODS_PURCHASE", "EXCHANGE_RATE", "SHIPPING", "LABOR", "RENT", "MARKETING"),
	{entity.BusinessTypeRetail, "GENERAL_RETAIL"}:               drivers("GOODS_PURCHASE", "EXCHANGE_RATE", "SHIPPING", "LABOR", "RENT", "MARKETING"),
	{entity.BusinessTypeRetail, "OTHER"}:                        drivers("GOODS_PURCHASE", "EXCHANGE_RATE", "SHIPPING", "LABOR", "RENT", "MARKETING"),
	{entity.BusinessTypeServices, "PERSONAL_SERVICES"}:          drivers("LABOR", "CONSUMABLES", "RENT", "MARKETING", "SOFTWARE", "ENERGY"),
	{entity.BusinessTypeServices, "HOME_SERVICES"}:              drivers("LABOR", "TRANSPORT", "TOOLS_EQUIPMENT", "CONSUMABLES", "FUEL", "MARKETING"),
	{entity.BusinessTypeServices, "REPAIR_MAINTENANCE"}:         drivers("SPARE_PARTS", "EXCHANGE_RATE", "LABOR", "TOOLS_EQUIPMENT", "RENT", "TRANSPORT"),
	{entity.BusinessTypeServices, "OTHER"}:                      drivers("LABOR", "CONSUMABLES", "RENT", "TRANSPORT", "SOFTWARE", "MARKETING"),
	{entity.BusinessTypeManufacturing, "CONSUMER_GOODS"}:        drivers("RAW_MATERIALS", "EXCHANGE_RATE", "LABOR", "ENERGY", "PACKAGING", "MACHINERY"),
	{entity.BusinessTypeManufacturing, "INDUSTRIAL_GOODS"}:      drivers("RAW_MATERIALS", "EXCHANGE_RATE", "LABOR", "ENERGY", "MACHINERY", "MAINTENANCE"),
	{entity.BusinessTypeManufacturing, "FOOD_PRODUCTION"}:       drivers("FOOD_INPUTS", "LABOR", "ENERGY", "PACKAGING", "SHIPPING", "SPOILAGE"),
	{entity.BusinessTypeManufacturing, "OTHER"}:                 drivers("RAW_MATERIALS", "EXCHANGE_RATE", "LABOR", "ENERGY", "MACHINERY", "SHIPPING"),
	{entity.BusinessTypeFoodAndBeverage, "RESTAURANT"}:          drivers("FOOD_INPUTS", "LABOR", "RENT", "ENERGY", "PACKAGING", "DELIVERY"),
	{entity.BusinessTypeFoodAndBeverage, "CAFE"}:                drivers("FOOD_INPUTS", "LABOR", "RENT", "ENERGY", "PACKAGING", "EQUIPMENT"),
	{entity.BusinessTypeFoodAndBeverage, "BAKERY"}:              drivers("FOOD_INPUTS", "LABOR", "ENERGY", "PACKAGING", "RENT", "EQUIPMENT"),
	{entity.BusinessTypeFoodAndBeverage, "CATERING"}:            drivers("FOOD_INPUTS", "LABOR", "TRANSPORT", "PACKAGING", "EQUIPMENT", "EVENT_LOGISTICS"),
	{entity.BusinessTypeFoodAndBeverage, "OTHER"}:               drivers("FOOD_INPUTS", "LABOR", "RENT", "ENERGY", "PACKAGING", "DELIVERY"),
	{entity.BusinessTypeTechnology, "SAAS"}:                     drivers("TEAM_SALARIES", "CLOUD_INFRASTRUCTURE", "EXTERNAL_APIS", "CUSTOMER_ACQUISITION", "SUPPORT", "SOFTWARE"),
	{entity.BusinessTypeTechnology, "SOFTWARE_SERVICES"}:        drivers("TEAM_SALARIES", "CONTRACTORS", "CLOUD_INFRASTRUCTURE", "SOFTWARE", "CUSTOMER_ACQUISITION", "SUPPORT"),
	{entity.BusinessTypeTechnology, "ECOMMERCE_PLATFORM"}:       drivers("TEAM_SALARIES", "CLOUD_INFRASTRUCTURE", "PAYMENT_FEES", "CUSTOMER_ACQUISITION", "SUPPORT", "LOGISTICS"),
	{entity.BusinessTypeTechnology, "OTHER"}:                    drivers("TEAM_SALARIES", "CLOUD_INFRASTRUCTURE", "EXTERNAL_APIS", "SOFTWARE", "CUSTOMER_ACQUISITION", "SUPPORT"),
	{entity.BusinessTypeHealthcare, "CLINIC"}:                   drivers("CLINICAL_STAFF", "MEDICAL_SUPPLIES", "RENT", "MEDICAL_EQUIPMENT", "LAB_FEES", "INSURANCE"),
	{entity.BusinessTypeHealthcare, "DENTAL"}:                   drivers("DENTIST_TIME", "DENTAL_MATERIALS", "DENTAL_EQUIPMENT", "LAB_FEES", "RENT", "STAFF"),
	{entity.BusinessTypeHealthcare, "DIAGNOSTIC"}:               drivers("SPECIALIST_STAFF", "TEST_KITS", "MEDICAL_EQUIPMENT", "MAINTENANCE", "RENT", "ENERGY"),
	{entity.BusinessTypeHealthcare, "WELLNESS"}:                 drivers("SPECIALIST_STAFF", "CONSUMABLES", "RENT", "EQUIPMENT", "MARKETING", "SOFTWARE"),
	{entity.BusinessTypeHealthcare, "OTHER"}:                    drivers("CLINICAL_STAFF", "MEDICAL_SUPPLIES", "RENT", "MEDICAL_EQUIPMENT", "INSURANCE", "SOFTWARE"),
	{entity.BusinessTypeEducation, "SCHOOL"}:                    drivers("TEACHER_SALARIES", "RENT", "EDUCATION_MATERIALS", "TECHNOLOGY", "UTILITIES", "ADMIN_STAFF"),
	{entity.BusinessTypeEducation, "TRAINING_CENTER"}:           drivers("INSTRUCTOR_FEES", "RENT", "EDUCATION_MATERIALS", "MARKETING", "TECHNOLOGY", "ADMIN_STAFF"),
	{entity.BusinessTypeEducation, "ONLINE_EDUCATION"}:          drivers("INSTRUCTOR_FEES", "CONTENT_PRODUCTION", "PLATFORM_INFRASTRUCTURE", "MARKETING", "SUPPORT", "SOFTWARE"),
	{entity.BusinessTypeEducation, "PRIVATE_TUTOR"}:             drivers("SPECIALIST_TIME", "TRANSPORT", "EDUCATION_MATERIALS", "MARKETING", "SOFTWARE", "INTERNET"),
	{entity.BusinessTypeEducation, "OTHER"}:                     drivers("INSTRUCTOR_FEES", "RENT", "EDUCATION_MATERIALS", "TECHNOLOGY", "MARKETING", "ADMIN_STAFF"),
	{entity.BusinessTypeConstruction, "GENERAL_CONTRACTOR"}:     drivers("CONSTRUCTION_MATERIALS", "LABOR", "SUBCONTRACTORS", "MACHINERY", "FUEL", "FINANCING"),
	{entity.BusinessTypeConstruction, "SPECIALTY_CONTRACTOR"}:   drivers("SPECIALTY_MATERIALS", "SKILLED_LABOR", "TOOLS_EQUIPMENT", "TRANSPORT", "INSURANCE", "SUBCONTRACTORS"),
	{entity.BusinessTypeConstruction, "DESIGN_BUILD"}:           drivers("DESIGN_TEAM", "CONSTRUCTION_MATERIALS", "SUBCONTRACTORS", "SOFTWARE", "PROJECT_FINANCING", "PERMITS"),
	{entity.BusinessTypeConstruction, "OTHER"}:                  drivers("CONSTRUCTION_MATERIALS", "LABOR", "SUBCONTRACTORS", "MACHINERY", "TRANSPORT", "FINANCING"),
	{entity.BusinessTypeTransportation, "DELIVERY"}:             drivers("DRIVERS", "FUEL", "VEHICLE_MAINTENANCE", "FLEET", "INSURANCE", "DISPATCH_TECHNOLOGY"),
	{entity.BusinessTypeTransportation, "FREIGHT"}:              drivers("DRIVERS", "FUEL", "FLEET", "VEHICLE_MAINTENANCE", "TOLLS", "INSURANCE"),
	{entity.BusinessTypeTransportation, "PASSENGER_TRANSPORT"}:  drivers("DRIVERS", "FUEL", "FLEET", "VEHICLE_MAINTENANCE", "INSURANCE", "PERMITS"),
	{entity.BusinessTypeTransportation, "OTHER"}:                drivers("DRIVERS", "FUEL", "FLEET", "VEHICLE_MAINTENANCE", "INSURANCE", "DISPATCH_TECHNOLOGY"),
	{entity.BusinessTypeHospitality, "HOTEL"}:                   drivers("STAFF", "ENERGY", "FOOD_INPUTS", "HOUSEKEEPING_SUPPLIES", "MAINTENANCE", "BOOKING_FEES"),
	{entity.BusinessTypeHospitality, "GUEST_HOUSE"}:             drivers("STAFF", "ENERGY", "FOOD_INPUTS", "HOUSEKEEPING_SUPPLIES", "RENT", "BOOKING_FEES"),
	{entity.BusinessTypeHospitality, "EVENT_VENUE"}:             drivers("EVENT_STAFF", "ENERGY", "EQUIPMENT", "CLEANING", "MARKETING", "MAINTENANCE"),
	{entity.BusinessTypeHospitality, "OTHER"}:                   drivers("STAFF", "ENERGY", "CONSUMABLES", "MAINTENANCE", "MARKETING", "BOOKING_FEES"),
	{entity.BusinessTypeProfessional, "CONSULTING"}:             drivers("SPECIALIST_TIME", "TEAM_SALARIES", "CONTRACTORS", "SOFTWARE", "TRAVEL", "MARKETING"),
	{entity.BusinessTypeProfessional, "LEGAL"}:                  drivers("LAWYER_TIME", "TEAM_SALARIES", "RESEARCH_SERVICES", "OFFICE_RENT", "SOFTWARE", "COURT_FEES"),
	{entity.BusinessTypeProfessional, "ACCOUNTING"}:             drivers("ACCOUNTANT_TIME", "TEAM_SALARIES", "SOFTWARE", "OFFICE_RENT", "COMPLIANCE", "TRAINING"),
	{entity.BusinessTypeProfessional, "DESIGN_AGENCY"}:          drivers("CREATIVE_TEAM", "CONTRACTORS", "SOFTWARE", "EQUIPMENT", "MARKETING", "OFFICE_RENT"),
	{entity.BusinessTypeProfessional, "OTHER"}:                  drivers("SPECIALIST_TIME", "TEAM_SALARIES", "CONTRACTORS", "SOFTWARE", "OFFICE_RENT", "MARKETING"),
	{entity.BusinessTypeAgriculture, "FARMING"}:                 drivers("SEEDS_INPUTS", "WATER", "FERTILIZER", "LABOR", "FUEL", "MACHINERY"),
	{entity.BusinessTypeAgriculture, "LIVESTOCK"}:               drivers("FEED", "ANIMAL_HEALTH", "WATER", "LABOR", "ENERGY", "TRANSPORT"),
	{entity.BusinessTypeAgriculture, "AGRICULTURAL_SERVICES"}:   drivers("SKILLED_LABOR", "FUEL", "MACHINERY", "MAINTENANCE", "SPARE_PARTS", "TRANSPORT"),
	{entity.BusinessTypeAgriculture, "OTHER"}:                   drivers("AGRICULTURAL_INPUTS", "WATER", "LABOR", "FUEL", "MACHINERY", "TRANSPORT"),
	{entity.BusinessTypeEntertainmentMedia, "MEDIA_PRODUCTION"}: drivers("CREATIVE_TEAM", "TALENT", "EQUIPMENT", "LOCATION_FEES", "POST_PRODUCTION", "MARKETING"),
	{entity.BusinessTypeEntertainmentMedia, "EVENTS"}:           drivers("EVENT_STAFF", "VENUE", "TALENT", "EQUIPMENT", "LOGISTICS", "MARKETING"),
	{entity.BusinessTypeEntertainmentMedia, "CREATOR_BUSINESS"}: drivers("CREATOR_TIME", "EQUIPMENT", "PLATFORM_FEES", "CONTRACTORS", "SOFTWARE", "MARKETING"),
	{entity.BusinessTypeEntertainmentMedia, "OTHER"}:            drivers("CREATIVE_TEAM", "TALENT", "EQUIPMENT", "CONTRACTORS", "SOFTWARE", "MARKETING"),
	{entity.BusinessTypeOther, "OTHER"}:                         drivers("LABOR", "GOODS_PURCHASE", "RENT", "ENERGY", "TRANSPORT", "MARKETING"),
}

func behaviorDefinitions(business *entity.Business) []entity.QuestionDefinition {
	subtype := entity.NormalizeBusinessSubtype(valueOrEmpty(business.BusinessSubtype))
	presentation, ok := behaviorPresentations[behaviorKey{business.BusinessType, subtype}]
	if !ok {
		presentation = behaviorPresentations[behaviorKey{business.BusinessType, "OTHER"}]
	}
	options := make([]entity.QuestionOption, 0, len(presentation.costDriverOptions))
	for _, value := range presentation.costDriverOptions {
		options = append(options, option(value, "behavior.costDriver."+value))
	}
	return []entity.QuestionDefinition{
		{ID: behaviorCostDrivers, Type: entity.QuestionMultiChoice, LabelKey: "behavior.question.costDrivers", HintKey: "behavior.hint.costDrivers", Section: "BEHAVIOR", Importance: entity.QuestionRecommended, Options: options, MaxSelections: 3, AllowOtherText: true},
		{ID: behaviorCostImpactLag, Type: entity.QuestionSingleChoice, LabelKey: "behavior.question.costImpactLag", HintKey: "behavior.hint.costImpactLag", Section: "BEHAVIOR", Importance: entity.QuestionRecommended, Options: behaviorOptions("costImpactLag", "IMMEDIATE", "WEEKS", "ONE_TO_THREE_MONTHS", "THREE_TO_SIX_MONTHS", "OVER_SIX_MONTHS")},
		{ID: behaviorRepricingLag, Type: entity.QuestionSingleChoice, LabelKey: "behavior.question.repricingLag", HintKey: "behavior.hint.repricingLag", Section: "BEHAVIOR", Importance: entity.QuestionRecommended, Options: behaviorOptions("repricingLag", "IMMEDIATE", "UNDER_ONE_MONTH", "ONE_TO_THREE_MONTHS", "THREE_TO_SIX_MONTHS", "CONSTRAINED")},
		{ID: behaviorCapacityFlexibility, Type: entity.QuestionSingleChoice, LabelKey: "behavior.question.capacityFlexibility", HintKey: "behavior.hint.capacityFlexibility", Section: "BEHAVIOR", Importance: entity.QuestionRecommended, Options: behaviorOptions("capacityFlexibility", "VERY_LOW", "LOW", "MEDIUM", "HIGH")},
		{ID: behaviorCriticalResourceDependency, Type: entity.QuestionSingleChoice, LabelKey: "behavior.question.criticalResourceDependency", HintKey: "behavior.hint.criticalResourceDependency", Section: "BEHAVIOR", Importance: entity.QuestionRecommended, Options: behaviorOptions("dependency", "LOW", "MEDIUM", "HIGH", "VERY_HIGH")},
	}
}

func behaviorOptions(group string, values ...string) []entity.QuestionOption {
	result := make([]entity.QuestionOption, 0, len(values))
	for _, value := range values {
		result = append(result, option(value, "behavior.option."+group+"."+value))
	}
	return result
}

func behaviorProfileFromAnswers(business *entity.Business, answers map[string]entity.QuestionnaireAnswer) entity.BusinessBehaviorProfile {
	validAnswers := make(map[string]entity.QuestionnaireAnswer, len(behaviorQuestionIDs))
	for _, definition := range behaviorDefinitions(business) {
		if answer, ok := answers[definition.ID]; ok && answerStillValid(definition, answer) {
			validAnswers[definition.ID] = answer
		}
	}
	profile := entity.BusinessBehaviorProfile{}
	if answer, ok := validAnswers[behaviorCostDrivers]; ok && answer.Quality != entity.QualityUnknown && answer.Quality != entity.QualitySkipped {
		var values []string
		if json.Unmarshal(answer.Value, &values) == nil {
			for _, value := range values {
				if strings.HasPrefix(value, "OTHER:") {
					other := strings.TrimSpace(strings.TrimPrefix(value, "OTHER:"))
					if other != "" {
						profile.CostDriversOther = &other
					}
					profile.CostDrivers = append(profile.CostDrivers, "OTHER")
				} else {
					profile.CostDrivers = append(profile.CostDrivers, value)
				}
			}
		}
	}
	profile.CostImpactLag = behaviorAnswerString(validAnswers, behaviorCostImpactLag)
	profile.RepricingLag = behaviorAnswerString(validAnswers, behaviorRepricingLag)
	profile.CapacityFlexibility = behaviorAnswerString(validAnswers, behaviorCapacityFlexibility)
	profile.CriticalResourceDependency = behaviorAnswerString(validAnswers, behaviorCriticalResourceDependency)
	return profile
}

func behaviorAnswerString(answers map[string]entity.QuestionnaireAnswer, id string) string {
	answer, ok := answers[id]
	if !ok || answer.Quality == entity.QualityUnknown || answer.Quality == entity.QualitySkipped {
		return ""
	}
	value, _ := jsonString(answer.Value)
	return value
}
