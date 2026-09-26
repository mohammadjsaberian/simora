package state

import "simora/internal/business/entity"

func option(value, key string) entity.QuestionOption {
	return entity.QuestionOption{Value: value, LabelKey: key}
}

func typeOptions() []entity.QuestionOption {
	items := entity.BusinessTaxonomy()
	result := make([]entity.QuestionOption, 0, len(items))
	for _, item := range items {
		result = append(result, option(string(item.Type), "business.type."+string(item.Type)))
	}
	return result
}

func subtypeOptions(businessType entity.BusinessType) []entity.QuestionOption {
	for _, item := range entity.BusinessTaxonomy() {
		if item.Type != businessType {
			continue
		}
		result := make([]entity.QuestionOption, 0, len(item.Subtypes))
		for _, subtype := range item.Subtypes {
			result = append(result, option(subtype, "business.subtype."+string(businessType)+"."+subtype))
		}
		return result
	}
	return nil
}

func modelOptions() []entity.QuestionOption {
	values := []entity.BusinessModel{entity.BusinessModelPhysicalProducts, entity.BusinessModelServices,
		entity.BusinessModelSubscription, entity.BusinessModelProjects, entity.BusinessModelBooking,
		entity.BusinessModelMarketplace, entity.BusinessModelMixed, entity.BusinessModelOther}
	result := make([]entity.QuestionOption, 0, len(values))
	for _, value := range values {
		result = append(result, option(string(value), "business.model."+string(value)))
	}
	return result
}

func onboardingDefinitions(business *entity.Business) []entity.QuestionDefinition {
	definitions := []entity.QuestionDefinition{
		{ID: "profile.type", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.type", HintKey: "hint.profile.type", Section: "IDENTITY", Importance: entity.QuestionRequired, Options: typeOptions()},
		{ID: "profile.subtype", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.subtype", HintKey: "hint.profile.subtype", Section: "IDENTITY", Importance: entity.QuestionRequired, Options: subtypeOptions(business.BusinessType)},
		{ID: "profile.model", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.model", HintKey: "hint.profile.model", Section: "MODEL", Importance: entity.QuestionRequired, Options: modelOptions()},
		{ID: "profile.country", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.country", HintKey: "hint.profile.country", Section: "IDENTITY", Importance: entity.QuestionRequired, Options: []entity.QuestionOption{option("IR", "country.IR"), option("AE", "country.AE"), option("TR", "country.TR"), option("US", "country.US"), option("ZZ", "country.OTHER")}},
		{ID: "profile.currency", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.currency", HintKey: "hint.profile.currency", Section: "IDENTITY", Importance: entity.QuestionRequired, Options: []entity.QuestionOption{option("IRR", "currency.IRR"), option("AED", "currency.AED"), option("TRY", "currency.TRY"), option("USD", "currency.USD"), option("EUR", "currency.EUR")}},
		{ID: "profile.timezone", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.timezone", HintKey: "hint.profile.timezone", Section: "IDENTITY", Importance: entity.QuestionRequired, Options: []entity.QuestionOption{option("Asia/Tehran", "timezone.Asia/Tehran"), option("Asia/Dubai", "timezone.Asia/Dubai"), option("Europe/Istanbul", "timezone.Europe/Istanbul"), option("UTC", "timezone.UTC")}},
		{ID: "profile.stage", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.stage", HintKey: "hint.profile.stage", Section: "IDENTITY", Importance: entity.QuestionOptional, AllowUnknown: true, Options: []entity.QuestionOption{option("IDEA", "stage.IDEA"), option("EARLY", "stage.EARLY"), option("ESTABLISHED", "stage.ESTABLISHED"), option("GROWING", "stage.GROWING")}},
		{ID: "profile.size", Type: entity.QuestionSingleChoice, LabelKey: "question.profile.size", HintKey: "hint.profile.size", Section: "IDENTITY", Importance: entity.QuestionOptional, AllowUnknown: true, Options: []entity.QuestionOption{option("SOLO", "size.SOLO"), option("MICRO", "size.MICRO"), option("SMALL", "size.SMALL"), option("MEDIUM", "size.MEDIUM")}},
	}
	definitions = append(definitions, behaviorDefinitions(business)...)
	return append(definitions, []entity.QuestionDefinition{
		{ID: "financial.monthly_revenue", Type: entity.QuestionMoney, LabelKey: "question.financial.monthly_revenue", HintKey: "hint.financial.monthly_revenue", Section: "FINANCIAL", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true},
		{ID: "cost.fixed_monthly", Type: entity.QuestionMoney, LabelKey: "question.cost.fixed_monthly", HintKey: "hint.cost.fixed_monthly", Section: "COSTS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true},
		{ID: "cost.raw_material_monthly", Type: entity.QuestionMoney, LabelKey: "question.cost.raw_material_monthly", HintKey: "hint.cost.raw_material_monthly", Section: "COSTS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true, CapabilitiesAny: []entity.BusinessCapability{entity.CapabilityUsesRawMaterials}},
		{ID: "cost.inventory_purchase_monthly", Type: entity.QuestionMoney, LabelKey: "question.cost.inventory_purchase_monthly", HintKey: "hint.cost.inventory_purchase_monthly", Section: "COSTS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true, CapabilitiesAny: []entity.BusinessCapability{entity.CapabilityPurchasesFinishedGoods}},
		{ID: "cost.consumables_monthly", Type: entity.QuestionMoney, LabelKey: "question.cost.consumables_monthly", HintKey: "hint.cost.consumables_monthly", Section: "COSTS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true, CapabilitiesAny: []entity.BusinessCapability{entity.CapabilityUsesConsumables}},
		{ID: "operations.capacity", Type: entity.QuestionNumber, LabelKey: "question.operations.capacity", HintKey: "hint.operations.capacity", Section: "OPERATIONS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true, CapabilitiesAny: []entity.BusinessCapability{entity.CapabilityCapacityBased}},
		{ID: "customers.active", Type: entity.QuestionNumber, LabelKey: "question.customers.active", HintKey: "hint.customers.active", Section: "CUSTOMERS", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true},
		{ID: "marketing.has_spend", Type: entity.QuestionBoolean, LabelKey: "question.marketing.has_spend", HintKey: "hint.marketing.has_spend", Section: "MARKETING", Importance: entity.QuestionOptional},
		{ID: "marketing.monthly_spend", Type: entity.QuestionMoney, LabelKey: "question.marketing.monthly_spend", HintKey: "hint.marketing.monthly_spend", Section: "MARKETING", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true, AnswerEquals: map[string]string{"marketing.has_spend": "true"}},
		{ID: "economic.business_cost_inflation", Type: entity.QuestionPercentage, LabelKey: "question.economic.business_cost_inflation", HintKey: "hint.economic.business_cost_inflation", Section: "ECONOMIC", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true},
		{ID: "economic.selling_price_change", Type: entity.QuestionPercentage, LabelKey: "question.economic.selling_price_change", HintKey: "hint.economic.selling_price_change", Section: "ECONOMIC", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true},
		{ID: "goals.concerns", Type: entity.QuestionMultiChoice, LabelKey: "question.goals.concerns", HintKey: "hint.goals.concerns", Section: "GOALS", Importance: entity.QuestionOptional, Options: []entity.QuestionOption{
			option("PROFIT", "goal.PROFIT"), option("SALES", "goal.SALES"), option("COSTS", "goal.COSTS"), option("PRICING", "goal.PRICING"), option("INFLATION", "goal.INFLATION"), option("GROWTH", "goal.GROWTH")}},
		{ID: "offerings.group_name", Type: entity.QuestionText, LabelKey: "question.offerings.group_name", HintKey: "hint.offerings.group_name", Section: "OFFERINGS", Importance: entity.QuestionRequired},
		{ID: "offerings.average_price", Type: entity.QuestionMoney, LabelKey: "question.offerings.average_price", HintKey: "hint.offerings.average_price", Section: "OFFERINGS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true},
		{ID: "offerings.direct_cost", Type: entity.QuestionMoney, LabelKey: "question.offerings.direct_cost", HintKey: "hint.offerings.direct_cost", Section: "OFFERINGS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true},
		{ID: "offerings.volume", Type: entity.QuestionNumber, LabelKey: "question.offerings.volume", HintKey: "hint.offerings.volume", Section: "OFFERINGS", Importance: entity.QuestionRecommended, AllowUnknown: true, AllowApproximate: true},
		{ID: "offerings.volume_unit", Type: entity.QuestionSingleChoice, LabelKey: "question.offerings.volume_unit", HintKey: "hint.offerings.volume_unit", Section: "OFFERINGS", Importance: entity.QuestionRecommended, Options: volumeUnitOptions(business), AnsweredAll: []string{"offerings.volume"}},
	}...)
}

func volumeUnitOptions(business *entity.Business) []entity.QuestionOption {
	values := []string{"UNITS", "ORDERS", "TRANSACTIONS", "CUSTOMERS", "APPOINTMENTS", "STUDENTS", "PROJECTS", "SUBSCRIPTIONS", "BOOKINGS", "HOURS"}
	switch business.BusinessType {
	case entity.BusinessTypeEducation:
		values = []string{"STUDENTS", "ENROLLMENTS", "CLASSES", "SESSIONS"}
	case entity.BusinessTypeHealthcare:
		values = []string{"APPOINTMENTS", "PATIENT_VISITS", "TREATMENTS", "SESSIONS"}
	case entity.BusinessTypeProfessional, entity.BusinessTypeConstruction:
		values = []string{"PROJECTS", "CLIENTS", "HOURS"}
	case entity.BusinessTypeFoodAndBeverage:
		values = []string{"ORDERS", "TRANSACTIONS", "CUSTOMERS"}
	case entity.BusinessTypeManufacturing:
		values = []string{"UNITS_PRODUCED", "BATCHES", "ORDERS"}
	}
	result := make([]entity.QuestionOption, 0, len(values))
	for _, value := range values {
		result = append(result, option(value, "unit."+value))
	}
	return result
}

func monthlyDefinitions(business *entity.Business) []entity.QuestionDefinition {
	return []entity.QuestionDefinition{
		{ID: "monthly.revenue", Type: entity.QuestionMoney, LabelKey: "question.monthly.revenue", HintKey: "hint.monthly.revenue", Section: "MONTHLY", Importance: entity.QuestionRequired, AllowUnknown: true, AllowApproximate: true},
		{ID: "monthly.volume", Type: entity.QuestionNumber, LabelKey: "question.monthly.volume", HintKey: "hint.monthly.volume", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true},
		{ID: "monthly.direct_cost", Type: entity.QuestionMoney, LabelKey: "question.monthly.direct_cost", HintKey: "hint.monthly.direct_cost", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true},
		{ID: "monthly.fixed_cost", Type: entity.QuestionMoney, LabelKey: "question.monthly.fixed_cost", HintKey: "hint.monthly.fixed_cost", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true},
		{ID: "monthly.customers", Type: entity.QuestionNumber, LabelKey: "question.monthly.customers", HintKey: "hint.monthly.customers", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true, CapabilitiesAny: []entity.BusinessCapability{entity.CapabilityTransactionBased, entity.CapabilityServiceBased, entity.CapabilitySubscriptionBased, entity.CapabilityProjectBased, entity.CapabilityBookingBased}},
		{ID: "monthly.capacity", Type: entity.QuestionNumber, LabelKey: "question.monthly.capacity", HintKey: "hint.monthly.capacity", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true, CapabilitiesAny: []entity.BusinessCapability{entity.CapabilityCapacityBased}},
		{ID: "monthly.cost_change_rate", Type: entity.QuestionPercentage, LabelKey: "question.monthly.cost_change_rate", HintKey: "hint.monthly.cost_change_rate", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true},
		{ID: "monthly.selling_price_change", Type: entity.QuestionPercentage, LabelKey: "question.monthly.selling_price_change", HintKey: "hint.monthly.selling_price_change", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true},
		{ID: "monthly.marketing_spend", Type: entity.QuestionMoney, LabelKey: "question.monthly.marketing_spend", HintKey: "hint.monthly.marketing_spend", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true, AllowApproximate: true, CapabilitiesAny: []entity.BusinessCapability{entity.CapabilityMarketingDependent}},
		{ID: "monthly.unusual_event", Type: entity.QuestionText, LabelKey: "question.monthly.unusual_event", HintKey: "hint.monthly.unusual_event", Section: "MONTHLY", Importance: entity.QuestionOptional, AllowUnknown: true},
	}
}
